package controllers

import "testing"

func TestDistinctCreatorCredential(t *testing.T) {
    for _, tc := range []struct { token string; others []string; want bool }{
        {"", []string{"general"}, false},
        {"general", []string{"general", "standing"}, false},
        {"metrics", []string{"general", "metrics"}, false},
        {"metrics", []string{"general", "standing"}, true},
    } {
        if got := distinctCreatorCredential(tc.token, tc.others...); got != tc.want {
            t.Errorf("distinctCreatorCredential(%q, %v) = %v", tc.token, tc.others, got)
        }
    }
}
