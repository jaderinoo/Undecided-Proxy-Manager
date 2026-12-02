package models

import "testing"

func TestValidateDomain(t *testing.T) {
	valid := []string{
		"example.com",
		"sub.example.com",
		"a.b.c.example.co.uk",
		"localhost",
		"my-app.example.com",
		"xn--fsq.com",
	}
	for _, d := range valid {
		if err := ValidateDomain(d); err != nil {
			t.Errorf("ValidateDomain(%q) = %v, want nil", d, err)
		}
	}

	invalid := []string{
		"",
		"-example.com",
		"example-.com",
		"example..com",
		".example.com",
		"example.com.",
		"exa mple.com",
		"example.com;",
		"example.com\n",
		"http://example.com",
		"example.com/path",
		"example.com{",
		"example.com}",
		"exa\"mple.com",
	}
	for _, d := range invalid {
		if err := ValidateDomain(d); err == nil {
			t.Errorf("ValidateDomain(%q) = nil, want error", d)
		}
	}
}

func TestValidateDomainLength(t *testing.T) {
	long := ""
	for i := 0; i < 260; i++ {
		long += "a"
	}
	if err := ValidateDomain(long); err == nil {
		t.Errorf("ValidateDomain(long domain) = nil, want error")
	}
}

func TestValidateBackendURL(t *testing.T) {
	valid := []string{
		"http://backend:8080",
		"https://backend.internal",
		"http://127.0.0.1:9000",
		"https://example.com/api",
		"http://backend:8080/api/v1",
	}
	for _, u := range valid {
		if err := ValidateBackendURL(u); err != nil {
			t.Errorf("ValidateBackendURL(%q) = %v, want nil", u, err)
		}
	}

	invalid := []string{
		"",
		"ftp://backend:8080",
		"backend:8080",
		"//backend:8080",
		"http://",
		"javascript:alert(1)",
		"http://127.0.0.1:1;\n    }\n    location /steal {",
		"http://backend:8080/api;\n}\nserver{",
		"http://backend:8080 extra",
		"http://backend:8080\t",
		"http://backend\"8080",
		"http://backend'8080",
		"http://backend{8080",
		"http://backend}8080",
		"http://backend;8080",
	}
	for _, u := range invalid {
		if err := ValidateBackendURL(u); err == nil {
			t.Errorf("ValidateBackendURL(%q) = nil, want error", u)
		}
	}
}

func TestParseAllowedIPRanges(t *testing.T) {
	ranges, err := ParseAllowedIPRanges(" 10.0.0.0/8, 192.168.1.1\n172.16.0.0/12 ")
	if err != nil {
		t.Fatalf("ParseAllowedIPRanges() error = %v", err)
	}
	want := []string{"10.0.0.0/8", "192.168.1.1", "172.16.0.0/12"}
	if len(ranges) != len(want) {
		t.Fatalf("ParseAllowedIPRanges() = %v, want %v", ranges, want)
	}
	for i := range want {
		if ranges[i] != want[i] {
			t.Errorf("range[%d] = %q, want %q", i, ranges[i], want[i])
		}
	}

	if _, err := ParseAllowedIPRanges(""); err != nil {
		t.Errorf("empty allow list should be valid, got %v", err)
	}
	for _, bad := range []string{"not-an-ip", "10.0.0.1; allow all", "10.0.0.0/8 extra"} {
		if _, err := ParseAllowedIPRanges(bad); err == nil {
			t.Errorf("ParseAllowedIPRanges(%q) = nil, want error", bad)
		}
	}
}

func TestValidateUserProxyStatus(t *testing.T) {
	if err := ValidateUserProxyStatus("active"); err != nil {
		t.Errorf("active: %v", err)
	}
	if err := ValidateUserProxyStatus("inactive"); err != nil {
		t.Errorf("inactive: %v", err)
	}
	if err := ValidateUserProxyStatus("error"); err == nil {
		t.Error("error status should be rejected from the user")
	}
}

func TestValidateMaxUploadMB(t *testing.T) {
	for _, mb := range []int{1, 25, 100, 10240} {
		if err := ValidateMaxUploadMB(mb); err != nil {
			t.Errorf("ValidateMaxUploadMB(%d) = %v, want nil", mb, err)
		}
	}
	for _, mb := range []int{0, -1, 10241} {
		if err := ValidateMaxUploadMB(mb); err == nil {
			t.Errorf("ValidateMaxUploadMB(%d) = nil, want error", mb)
		}
	}
}
