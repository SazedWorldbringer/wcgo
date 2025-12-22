package wc

import (
	"testing"
)

func TestCountBytes(t *testing.T) {
	tests := []struct {
		name    string
		content []byte
		want    int
	}{
		{
			name:    "nothing",
			content: []byte(""),
			want:    0,
		},
		{
			name: "long",
			content: []byte(`When counting only bytes, save some line- and word-counting
     overhead.  If FD is a 'regular' Unix file, using lseek is enough
     to get its 'size' in bytes.  Otherwise, read blocks of IO_BUFSIZE
     bytes at a time until EOF.  Note that the 'size' (number of bytes)
     that wc reports is smaller than stats.st_size when the file is not
     positioned at its beginning.  That's why the lseek calls below are
     necessary.`),
			want: 432,
		},
	}

	for _, tc := range tests {
		got := CountBytes(tc.content)

		if got != tc.want {
			t.Errorf("Fail: want: %d, got: %d\n", tc.want, got)
		}
	}
}

func TestCountLine(t *testing.T) {
	tests := []struct {
		name    string
		content []byte
		want    int
	}{
		{
			name:    "nothing",
			content: []byte(""),
			want:    0,
		},
		{
			name: "long",
			content: []byte(`To my brother
Captain Valentine Giles, R.G.
in the hope that
a work 2400 years old
may yet contain lessons worth consideration
by the soldier of today
this translation
is affectionately dedicated.`),
			want: 7,
		},
	}

	for _, tc := range tests {
		got := CountLines(tc.content)

		if got != tc.want {
			t.Errorf("Fail: want: %d, got: %d\n", tc.want, got)
		}
	}
}

func TestCountWords(t *testing.T) {
	tests := []struct {
		name    string
		content []byte
		want    int
	}{
		{
			name:    "nothing",
			content: []byte(""),
			want:    0,
		},
		{
			name:    "long",
			content: []byte("To my brother Captain Valentine Giles, R.G."),
			want:    7,
		},
	}

	for _, tc := range tests {
		got := CountWords(tc.content)

		if got != tc.want {
			t.Errorf("Fail: want: %d, got: %d\n", tc.want, got)
		}
	}

}
