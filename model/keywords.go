package model

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
)

type Keywords struct {
	regex []*regexp.Regexp
}

func (kw *Keywords) UnmarshalJSON(data []byte) error {

	var res []string
	kw.regex = nil

	if err := json.Unmarshal(data, &res); err != nil {
		return err
	}

	if len(res) == 0 {
		return nil
	}

	if slices.Contains(res, "") {
		return fmt.Errorf("empty string sent")
	}

	tempRegex := make([]*regexp.Regexp, 0, len(res))

	for _, r := range res {
		pattern, err := regexp.Compile(r)

		if err != nil {
			return err
		}

		tempRegex = append(tempRegex, pattern)
	}

	kw.regex = tempRegex

	return nil
}

func (kw *Keywords) Match(text string) bool {
	for _, pattern := range kw.regex {

		matched := pattern.MatchString(text)
		if matched {
			return true
		}

	}
	return false
}
