package main

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"golang.org/x/crypto/argon2"

	"usageview/internal/provider"
)

// Format v1: magic/version, salt, then AES-GCM nonce, ciphertext and tag.
// KDF parameters are fixed per version, never selected by an untrusted file.
const (
	vaultMagic      = "CUV\x01"
	vaultHeaderSize = len(vaultMagic) + 16
	vaultLimit      = 1 << 20
	snapshotAAD     = "CUV/snapshot/v1"
)

var errVaultLocked = errors.New("인증 저장소가 잠겨 있습니다")

// The UI owns the vault and serializes all access, including lock().
type vault struct {
	Keys         [3]string
	LocalCodex   bool
	codexHistory [sha256.Size]byte
	path         string
	header       [vaultHeaderSize]byte
	key          []byte
}

func openVault(dir, password string, create bool) (*vault, error) {
	v := &vault{path: filepath.Join(dir, "credentials.enc")}
	var body []byte
	salt := v.header[len(vaultMagic):]
	if create {
		// A fresh salt would strand all records encrypted by the missing vault.
		if _, err := os.Stat(v.path); errors.Is(err, os.ErrNotExist) {
			if _, err := os.Stat(filepath.Join(dir, "usage.db")); err == nil {
				return nil, errors.New("이력만 남았습니다. 앱 종료 후 data 폴더 이름을 변경하세요")
			} else if !errors.Is(err, os.ErrNotExist) {
				return nil, errors.New("기존 이력 파일을 확인할 수 없습니다")
			}
		} else if err != nil {
			return nil, errors.New("기존 인증 파일을 확인할 수 없습니다")
		}
		if password == "" {
			return nil, errors.New("마스터 비밀번호를 입력하세요")
		}
		copy(v.header[:], vaultMagic)
		rand.Read(salt)
	} else {
		f, err := os.Open(v.path)
		if err != nil {
			return nil, fmt.Errorf("인증 파일 열기 실패: %w", err)
		}
		data, err := io.ReadAll(io.LimitReader(f, vaultLimit+1))
		f.Close()
		if err != nil || len(data) > vaultLimit || len(data) < vaultHeaderSize+12+16 || !bytes.HasPrefix(data, []byte(vaultMagic)) {
			return nil, errors.New("인증 파일이 손상되었거나 지원하지 않는 형식입니다")
		}
		copy(v.header[:], data[:vaultHeaderSize])
		body = data[vaultHeaderSize:]
	}
	// RFC 9106 section 4, second recommended option.
	pass := []byte(password)
	v.key = argon2.IDKey(pass, salt, 3, 64*1024, 4, 32)
	clear(pass)
	if create {
		if err := v.write(true); err != nil {
			v.lock()
			return nil, err
		}
		return v, nil
	}
	aead, err := v.aead()
	if err != nil {
		v.lock()
		return nil, err
	}
	plain, err := aead.Open(nil, nil, body, v.header[:])
	defer clear(plain)
	// Older files contain only the three credential strings.
	var values []string
	if err != nil || json.Unmarshal(plain, &values) != nil || len(values) < 3 {
		v.lock()
		return nil, errors.New("비밀번호가 틀렸거나 인증 파일이 손상되었습니다")
	}
	copy(v.Keys[:], values)
	v.LocalCodex = len(values) > 3 && values[3] == "codex-home"
	if len(values) > 4 {
		if b, err := hex.DecodeString(values[4]); err == nil && len(b) == sha256.Size {
			copy(v.codexHistory[:], b)
		}
	}
	return v, nil
}

func (v *vault) lock() {
	clear(v.key)
	v.key = nil
	// Go strings are immutable. Drop references to credentials immediately.
	v.Keys = [3]string{}
	v.codexHistory = [sha256.Size]byte{}
}

// Carry over the original encrypted history identifier only after a successful
// usage request for the same user and workspace. Never keep the old token.
func (v *vault) replaceCodex(key string, local bool) error {
	previous := *v
	if provider.SameCodexLogin(v.Keys[0], key) {
		if v.codexHistory == [sha256.Size]byte{} {
			v.codexHistory = sha256.Sum256([]byte(v.Keys[0]))
		}
	} else {
		v.codexHistory = [sha256.Size]byte{}
	}
	v.Keys[0], v.LocalCodex = key, local
	if err := v.save(); err != nil {
		*v = previous
		return err
	}
	return nil
}

func (v *vault) aead() (cipher.AEAD, error) {
	if len(v.key) == 0 {
		return nil, errVaultLocked
	}
	block, err := aes.NewCipher(v.key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCMWithRandomNonce(block)
}

func (v *vault) seal(data []byte) ([]byte, error) {
	aead, err := v.aead()
	if err != nil {
		return nil, err
	}
	return aead.Seal(nil, nil, data, []byte(snapshotAAD)), nil
}

func (v *vault) unseal(data []byte) ([]byte, error) {
	aead, err := v.aead()
	if err != nil {
		return nil, err
	}
	plain, err := aead.Open(nil, nil, data, []byte(snapshotAAD))
	if err != nil {
		return nil, errors.New("사용량 기록 복호화 실패")
	}
	return plain, nil
}

func (v *vault) save() error { return v.write(false) }

func (v *vault) write(create bool) error {
	aead, err := v.aead()
	if err != nil {
		return err
	}
	values := v.Keys[:]
	if v.LocalCodex || v.codexHistory != [sha256.Size]byte{} {
		mode := ""
		if v.LocalCodex {
			mode = "codex-home"
		}
		values = append(values, mode, hex.EncodeToString(v.codexHistory[:]))
	}
	plain, err := json.Marshal(values)
	if err != nil {
		return errors.New("인증 정보 변환 실패")
	}
	defer clear(plain)
	if len(plain)+vaultHeaderSize+aead.Overhead() > vaultLimit {
		return errors.New("인증 정보가 너무 큽니다")
	}
	data := make([]byte, vaultHeaderSize, vaultHeaderSize+len(plain)+aead.Overhead())
	copy(data, v.header[:])
	data = aead.Seal(data, nil, plain, v.header[:])
	if err := replaceVault(v.path, data, create); err != nil {
		if errors.Is(err, os.ErrExist) {
			return errors.New("인증 파일이 이미 있습니다. 기존 비밀번호로 잠금을 해제하세요")
		}
		return fmt.Errorf("인증 파일 저장 실패: %w", err)
	}
	return nil
}

// Commit an already encrypted file by a single same-directory rename. Without
// REPLACE_EXISTING the initial create cannot overwrite a concurrent creator.
func replaceVault(path string, data []byte, create bool) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".credentials-*.tmp")
	if err != nil {
		return err
	}
	name := tmp.Name()
	committed := false
	defer func() {
		if !committed {
			_ = os.Remove(name)
		}
	}()
	if _, err = tmp.Write(data); err == nil {
		err = tmp.Sync()
	}
	closeErr := tmp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	err = commitVault(name, path, create)
	committed = err == nil
	return err
}
