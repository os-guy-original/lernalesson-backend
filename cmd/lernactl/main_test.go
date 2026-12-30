package main

import "testing"

func TestParseBuildArgs(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantOut string
		wantDir string
		wantErr bool
	}{
		{name: "dir then flag", args: []string{"course", "-o", "out.lern"}, wantOut: "out.lern", wantDir: "course"},
		{name: "flag then dir", args: []string{"-o", "out.lern", "course"}, wantOut: "out.lern", wantDir: "course"},
		{name: "long flag", args: []string{"--output", "out.lern", "course"}, wantOut: "out.lern", wantDir: "course"},
		{name: "missing output", args: []string{"course"}, wantErr: true},
		{name: "missing dir", args: []string{"-o", "out.lern"}, wantErr: true},
		{name: "output without value", args: []string{"course", "-o"}, wantErr: true},
		{name: "two dirs", args: []string{"a", "b", "-o", "out.lern"}, wantErr: true},
		{name: "two outputs", args: []string{"a", "-o", "one", "-o", "two"}, wantErr: true},
		{name: "unknown flag", args: []string{"-x", "a", "-o", "out.lern"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, dir, err := parseBuildArgs(tt.args)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got out=%q dir=%q", out, dir)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if out != tt.wantOut || dir != tt.wantDir {
				t.Fatalf("got out=%q dir=%q, want out=%q dir=%q", out, dir, tt.wantOut, tt.wantDir)
			}
		})
	}
}
