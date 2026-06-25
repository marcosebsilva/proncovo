package hamilton_scraper

import (
	"regexp"
	"strconv"
)

func extractPage(href string) int {
	re := regexp.MustCompile(`pagination\('[^']*',\s*'([^']*)'`)
	matches := re.FindStringSubmatch(href)

	if len(matches) < 2 {
		return 0
	}

	num, err := strconv.Atoi(matches[1])

	if err != nil {
		return 0
	}

	return num
}


