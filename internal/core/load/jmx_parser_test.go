package load

import (
	"bytes"
	"encoding/xml"
	"io"
	"strings"
	"testing"
)

func countXMLElement(t *testing.T, data []byte, name string) int {
	t.Helper()
	dec := xml.NewDecoder(bytes.NewReader(data))
	count := 0
	for {
		tok, err := dec.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("generated JMX is not valid XML: %v\n%s", err, string(data))
		}
		if se, ok := tok.(xml.StartElement); ok && se.Name.Local == name {
			count++
		}
	}
	return count
}

func TestHttpReqParseToJmx_EscapesXMLInjection(t *testing.T) {
	payload := `</stringProp><SystemSampler testname="pwn"/><stringProp name="x">`
	reqs := []RunLoadTestHttpParam{
		{
			Method:   "GET",
			Protocol: "http",
			Hostname: payload,
			Port:     "8080",
			Path:     "/api?" + "k=" + payload,
		},
		{
			Method:   "POST",
			Protocol: "https",
			Hostname: "example.com",
			Port:     "443",
			Path:     "/submit",
			BodyData: "{\n\"cmd\": \"" + payload + "\"\n}",
		},
	}

	out, err := httpReqParseToJmx(reqs)
	if err != nil {
		t.Fatalf("httpReqParseToJmx failed: %v", err)
	}

	wrapped := []byte("<root>" + out + "</root>")
	if got := countXMLElement(t, wrapped, "SystemSampler"); got != 0 {
		t.Fatalf("expected 0 SystemSampler elements, got %d\n%s", got, out)
	}
	if !strings.Contains(out, "&lt;SystemSampler") {
		t.Fatalf("expected escaped SystemSampler payload in output:\n%s", out)
	}
	if !strings.Contains(out, "&#xd;") {
		t.Fatalf("expected newline converted to &#xd; in POST BodyData:\n%s", out)
	}
}

func TestHttpReqParseToJmx_RejectsInvalidMethodAndProtocol(t *testing.T) {
	cases := []struct {
		name string
		req  RunLoadTestHttpParam
	}{
		{
			name: "invalid method",
			req:  RunLoadTestHttpParam{Method: "DELETE", Protocol: "http", Hostname: "example.com", Port: "80", Path: "/"},
		},
		{
			name: "invalid protocol",
			req:  RunLoadTestHttpParam{Method: "GET", Protocol: "http<SystemSampler/>", Hostname: "example.com", Port: "80", Path: "/"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := httpReqParseToJmx([]RunLoadTestHttpParam{tc.req}); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestParseTestPlanStructToString_EscapesFields(t *testing.T) {
	payload := `"><SystemSampler testname="pwn"/>"`
	param := RunLoadTestParam{
		TestName:      payload,
		Duration:      "10",
		RampUpSteps:   "2",
		RampUpTime:    "5",
		VirtualUsers:  "1",
		AgentHostname: payload,
		LoadTestKey:   "key-1",
		HttpReqs: []RunLoadTestHttpParam{
			{
				Method:   "GET",
				Protocol: "http",
				Hostname: "example.com",
				Port:     "8080",
				Path:     "/health",
			},
		},
	}
	installInfo := &LoadGeneratorInstallInfo{
		InstallPath: "/opt/ant/jmeter",
	}

	var buf bytes.Buffer
	if err := parseTestPlanStructToString(&buf, param, installInfo); err != nil {
		t.Fatalf("parseTestPlanStructToString failed: %v", err)
	}

	if got := countXMLElement(t, buf.Bytes(), "SystemSampler"); got != 0 {
		t.Fatalf("expected 0 SystemSampler elements, got %d\n%s", got, buf.String())
	}
	if !strings.Contains(buf.String(), "&lt;SystemSampler") {
		t.Fatalf("expected escaped SystemSampler payload in test plan:\n%s", buf.String())
	}
}
