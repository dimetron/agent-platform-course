package main

import (
	"regexp"
	"strconv"
	"strings"
)

// A tag such as v1.8.1, 28.4.0-rootless or 6.6.0-26.8.1: numbers, then an optional suffix.
type version struct {
	raw    string
	nums   []int  // 1.8.1 -> [1 8 1]
	suffix string // "rootless", "26.8.1", "rc.2", or ""
}

var tagRE = regexp.MustCompile(`^v?(\d+(?:\.\d+){1,3})(?:[-+.]?(.*))?$`)

func parse(tag string) (version, bool) {
	m := tagRE.FindStringSubmatch(tag)
	if m == nil {
		return version{}, false
	}
	v := version{raw: tag, suffix: m[2]}
	for _, p := range strings.Split(m[1], ".") {
		n, err := strconv.Atoi(p)
		if err != nil {
			return version{}, false
		}
		v.nums = append(v.nums, n)
	}
	return v, true
}

func cmpNums(a, b []int) int {
	for i := 0; i < len(a) || i < len(b); i++ {
		x, y := 0, 0
		if i < len(a) {
			x = a[i]
		}
		if i < len(b) {
			y = b[i]
		}
		if x != y {
			if x < y {
				return -1
			}
			return 1
		}
	}
	return 0
}

// suffixNums reads a suffix that is itself a version (the Keycloak part of 6.6.0-26.8.1).
func suffixNums(s string) ([]int, bool) {
	if v, ok := parse(s); ok && v.suffix == "" {
		return v.nums, true
	}
	return nil, false
}

// comparable says whether a tag is a later or earlier release of the same thing as cur: the same kind
// of suffix. A release candidate is never a candidate for a pin that is not one.
func comparable(cur, t version) bool {
	_, curVer := suffixNums(cur.suffix)
	_, tVer := suffixNums(t.suffix)
	if curVer || tVer {
		return curVer && tVer
	}
	return cur.suffix == t.suffix
}

func less(a, b version) bool {
	if c := cmpNums(a.nums, b.nums); c != 0 {
		return c < 0
	}
	an, _ := suffixNums(a.suffix)
	bn, _ := suffixNums(b.suffix)
	return cmpNums(an, bn) < 0
}

// newest returns, among tags, the newest release comparable with cur, and the newest that keeps cur's
// major and minor numbers (the newest patch). Either is "" when cur cannot be read as a version.
func newest(cur string, tags []string) (latest, patch string) {
	c, ok := parse(cur)
	if !ok {
		return "", ""
	}
	best, bestPatch := c, c
	for _, t := range tags {
		v, ok := parse(t)
		if !ok || !comparable(c, v) || strings.HasPrefix(c.raw, "v") != strings.HasPrefix(v.raw, "v") {
			continue
		}
		if less(best, v) {
			best = v
		}
		if len(v.nums) > 1 && len(c.nums) > 1 && v.nums[0] == c.nums[0] && v.nums[1] == c.nums[1] && less(bestPatch, v) {
			bestPatch = v
		}
	}
	return best.raw, bestPatch.raw
}
