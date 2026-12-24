package main

const (
	minHeight    = 320
	cardGap      = 8
	cardStart    = barHeight + 6
	footerHeight = 40
)

var height = minHeight
var dashboardScroll int

// Reserve enough room for each plan even while a refresh has no data.
var cardSizes = [len(names)]int{128, 160, 176}

func cardHeight(i int) int { return cardSizes[i] }
func activeServices() []int {
	var ids []int
	if session != nil {
		for i, key := range session.Keys {
			if key != "" {
				ids = append(ids, i)
			}
		}
	}
	return ids
}

func contentHeight(ids []int) int {
	h := cardStart + footerHeight
	for j, i := range ids {
		if j > 0 {
			h += cardGap
		}
		h += cardHeight(i)
	}
	return max(minHeight, h)
}

func dashboardMaxScroll() int { return max(0, contentHeight(activeServices())-height) }

func openAddService() {
	if session == nil || len(activeServices()) == len(names) {
		return
	}
	page = addService
	fields(0)
}

func fitHeight(requested, workPixels int, dpi uintptr) int {
	limit := int(float64(workPixels) * 0.85 * 96 / float64(max(dpi, 1)))
	return max(minHeight, min(requested, limit))
}

func requestedHeight() int {
	if session != nil {
		return contentHeight(activeServices())
	}
	all := make([]int, len(cardSizes))
	for i := range all {
		all[i] = i
	}
	return max(minHeight, min(prefs.Height, contentHeight(all)))
}

func rememberHeight() {
	if session != nil && prefs.Height != height {
		prefs.Height = height
		if saveWindowPrefs(prefs) != nil {
			warning = "창 높이 저장 실패"
		}
	}
}

var viewportActive bool

func withViewport(render func()) { viewportActive = true; clipViewport(render); viewportActive = false }
