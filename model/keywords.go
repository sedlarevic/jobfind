package model

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

type Keywords struct {
	regex *regexp.Regexp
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

	patterns := strings.Join(res, "|")

	regex, err := regexp.Compile(patterns)
	if err != nil {
		return err
	}

	kw.regex = regex

	return nil
}

func (kw *Keywords) Match(text string) bool {
	if kw.regex == nil {
		return false
	}
	return kw.regex.MatchString(text)
}
