// SPDX-License-Identifier: MIT

//go:build !functional && !integration

package main

import (
	"errors"
	"testing"
)

func TestParseShard(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		value   string
		want    shardSpec
		wantErr error
	}{
		{value: "", want: shardSpec{index: 0, total: 0}, wantErr: nil},
		{value: "1/1", want: shardSpec{index: 0, total: 1}, wantErr: nil},
		{value: "3/4", want: shardSpec{index: 2, total: 4}, wantErr: nil},
		{value: "3", want: shardSpec{index: 0, total: 0}, wantErr: errShardBadFormat},
		{value: "1/0", want: shardSpec{index: 0, total: 0}, wantErr: errShardTotalRange},
		{value: "0/2", want: shardSpec{index: 0, total: 0}, wantErr: errShardIndexRange},
		{value: "3/2", want: shardSpec{index: 0, total: 0}, wantErr: errShardIndexRange},
	} {
		got, err := parseShard(tc.value)
		if !errors.Is(err, tc.wantErr) {
			t.Errorf("parseShard(%q) error = %v, want %v", tc.value, err, tc.wantErr)
		}

		if got != tc.want {
			t.Errorf("parseShard(%q) = %+v, want %+v", tc.value, got, tc.want)
		}
	}

	for _, value := range []string{"a/2", "1/b"} {
		if _, err := parseShard(value); err == nil {
			t.Errorf("parseShard(%q): want a number error, got nil", value)
		}
	}
}
