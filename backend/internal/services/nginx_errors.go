package services

import (
	"context"
	"os/exec"
	"strings"
	"time"
)

// NginxErrorLine is one recent error-log entry for a single site.
type NginxErrorLine struct {
	Time    string `json:"time"`
	Message string `json:"message"`
}

// TailNginxErrors reads the tail of the nginx error log inside the nginx
// container and returns the newest lines that mention domain. The log files
// are large, so only the last 256KB is read.
func TailNginxErrors(container, domain string, limit int) ([]NginxErrorLine, error) {
	if container == "" || domain == "" {
		return []NginxErrorLine{}, nil
	}
	if limit <= 0 {
		limit = 8
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "docker", "exec", container, "tail", "-c", "262144", "/var/log/nginx/error.log")
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	return FilterNginxErrors(string(out), domain, limit), nil
}

// FilterNginxErrors keeps lines for domain that describe a failed request
// (oversized body, upstream failure, timeouts) and returns the newest ones.
func FilterNginxErrors(logText, domain string, limit int) []NginxErrorLine {
	if limit <= 0 {
		limit = 8
	}
	var matched []NginxErrorLine
	for _, line := range strings.Split(logText, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || !lineMentionsDomain(line, domain) || !interestingNginxError(line) {
			continue
		}
		matched = append(matched, formatNginxError(line))
	}
	if len(matched) > limit {
		matched = matched[len(matched)-limit:]
	}
	// Newest first.
	for i, j := 0, len(matched)-1; i < j; i, j = i+1, j-1 {
		matched[i], matched[j] = matched[j], matched[i]
	}
	if matched == nil {
		return []NginxErrorLine{}
	}
	return matched
}

func lineMentionsDomain(line, domain string) bool {
	return strings.Contains(line, "server: "+domain+",") ||
		strings.Contains(line, "server: "+domain+" ") ||
		strings.Contains(line, `host: "`+domain+`"`)
}

func interestingNginxError(line string) bool {
	needles := []string{
		"client intended to send too large",
		"connect() failed",
		"no live upstreams",
		"upstream timed out",
		"upstream prematurely closed",
		"recv() failed",
	}
	for _, needle := range needles {
		if strings.Contains(line, needle) {
			return true
		}
	}
	return false
}

func formatNginxError(line string) NginxErrorLine {
	when := ""
	message := line
	if len(line) >= 19 && line[4] == '/' && line[7] == '/' && line[10] == ' ' {
		when = line[:19]
		message = strings.TrimSpace(line[19:])
	}
	if len(message) > 240 {
		message = message[:240] + "…"
	}
	return NginxErrorLine{Time: when, Message: message}
}
