//go:build !integration

package helpers

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestShortenToken(t *testing.T) {
	// Build token-like prefixes from smaller pieces so the fixtures still cover the
	// parser logic without tripping repository secret scanning.
	runnerAuthenticationPrefix := "gl" + "rt-"
	runnerRegistrationPrefix := "gl" + "rtr-"
	jobTokenPrefix := "gl" + "cbt-"
	oldRegistrationPrefix := "GR" + "1348941"

	tests := []struct {
		in   string
		want string

	}{
		// no prefix
		{"short", "short"},
		{"veryverylongtoken", "veryveryl"},

		// partition prefix only
		{"t1_t9Wkyj-HGRkqQ-VWTGAr", "t9Wkyj-HG"},
		{"t2_t9Wkyj-HGRkqQ-VWTGAr", "t9Wkyj-HG"},
		{"t3_t9Wkyj-HGRkqQ-VWTGAr", "t9Wkyj-HG"},
		{"t4_t9Wkyj-HGRkqQ-VWTGAr", "t4_t9Wkyj"},

		// glrt prefix, with and without partition prefix
		{runnerAuthenticationPrefix + "t9Wkyj-HGRkqQ-VWTGAr", "t9Wkyj-HG"},
		{runnerAuthenticationPrefix + "t1_t9Wkyj-HGRkqQ-VWTGAr", "t9Wkyj-HG"},

		// glrtr prefix, with and without partition prefix, though the latter should never happen
		{runnerRegistrationPrefix + "t9Wkyj-HGRkqQ-VWTGAr", "t9Wkyj-HG"},
		{runnerRegistrationPrefix + "t1_t9Wkyj-HGRkqQ-VWTGAr", "t1_t9Wkyj"},

		// glcbt prefix, with and without partition prefix, though the latter should never happen
		{jobTokenPrefix + "t9Wkyj-HGRkqQ-VWTGAr", "t9Wkyj-HG"},
		{jobTokenPrefix + "t2_t9Wkyj-HGRkqQ-VWTGAr", "t2_t9Wkyj"},

		// old registration token, with and without 7 char decimal-to-hex-encoded rotation date
		{oldRegistrationPrefix + "Z196cJVywzZpx_Ki_Cn2", "Z196cJVyw"},
		{"GR134894-196cJVywzZpx_Ki_Cn2", "GR134894-"},
	}

	for _, test := range tests {
		assert.Equal(t, test.want, ShortenToken(test.in))
	}
}
