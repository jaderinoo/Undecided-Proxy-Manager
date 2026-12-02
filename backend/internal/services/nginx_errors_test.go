package services

import "testing"

func TestFilterNginxErrors(t *testing.T) {
	logText := "" +
		"2026/12/01 22:23:15 [error] 31#31: *1 client intended to send too large body: 32083060 bytes, client: 192.168.50.1, server: drive.undecided.dev, request: \"POST /api/upload HTTP/2.0\", host: \"drive.undecided.dev\"\n" +
		"2026/12/01 22:23:28 [error] 31#31: *2 connect() failed (111: Connection refused) while connecting to upstream, client: 1.2.3.4, server: other.example.com, request: \"GET / HTTP/1.1\"\n" +
		"2026/12/01 22:24:01 [error] 31#31: *3 connect() failed (111: Connection refused) while connecting to upstream, client: 1.2.3.4, server: drive.undecided.dev, request: \"GET / HTTP/1.1\", upstream: \"http://192.168.50.100:3030/\"\n" +
		"2026/12/01 22:24:02 [notice] 31#31: signal process started\n"

	got := FilterNginxErrors(logText, "drive.undecided.dev", 8)
	if len(got) != 2 {
		t.Fatalf("FilterNginxErrors() returned %d lines, want 2: %#v", len(got), got)
	}
	if got[0].Time != "2026/12/01 22:24:01" {
		t.Errorf("newest line time = %q", got[0].Time)
	}
	if got[1].Time != "2026/12/01 22:23:15" {
		t.Errorf("older line time = %q", got[1].Time)
	}

	limited := FilterNginxErrors(logText, "drive.undecided.dev", 1)
	if len(limited) != 1 || limited[0].Time != "2026/12/01 22:24:01" {
		t.Errorf("limit 1 = %#v, want the newest drive line", limited)
	}
}
