package probe

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestIPCheckURLs_PrefersRichGeoInfoFirst(t *testing.T) {
	if len(ipCheckURLs) == 0 {
		t.Fatal("ipCheckURLs must not be empty")
	}
	if ipCheckURLs[0] != "https://ipinfo.io/json" {
		t.Errorf("expected ipinfo.io first for full geo/ASN metadata, got %q", ipCheckURLs[0])
	}
}

func TestFetchOutboundInfo_IPInfoMetadataAndASN(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"ip": "203.0.113.50",
			"city": "Tokyo",
			"region": "Tokyo",
			"country": "JP",
			"loc": "35.6895,139.6917",
			"org": "AS2516 KDDI CORPORATION",
			"timezone": "Asia/Tokyo"
		}`))
	}))
	defer srv.Close()

	info, err := fetchOutboundInfo(srv.Client(), []string{srv.URL})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if info.IP != "203.0.113.50" {
		t.Errorf("IP = %q, want 203.0.113.50", info.IP)
	}
	if info.ASN != "AS2516" {
		t.Errorf("ASN = %q, want AS2516", info.ASN)
	}
	if info.Org != "KDDI CORPORATION" {
		t.Errorf("Org = %q, want KDDI CORPORATION", info.Org)
	}
	if info.Country != "JP" || info.City != "Tokyo" || info.Region != "Tokyo" {
		t.Errorf("geo mismatch: %+v", info)
	}
	if info.Timezone != "Asia/Tokyo" || info.Loc != "35.6895,139.6917" {
		t.Errorf("tz/loc mismatch: %+v", info)
	}
}

func TestFetchOutboundInfo_FallsBackOnErrorAndPlainText(t *testing.T) {
	badSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer badSrv.Close()

	plainSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("198.51.100.7\n"))
	}))
	defer plainSrv.Close()

	info, err := fetchOutboundInfo(badSrv.Client(), []string{badSrv.URL, plainSrv.URL})
	if err != nil {
		t.Fatalf("expected fallback to succeed, got error: %v", err)
	}
	if info.IP != "198.51.100.7" {
		t.Errorf("IP = %q, want 198.51.100.7", info.IP)
	}
}

func TestFetchOutboundInfo_AllFail(t *testing.T) {
	badSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer badSrv.Close()

	if _, err := fetchOutboundInfo(badSrv.Client(), []string{badSrv.URL}); err == nil {
		t.Fatal("expected error when all endpoints fail")
	}
}

func TestDetectGatewayHeuristic(t *testing.T) {
	if !detectGatewayHeuristic("1.2.3.4", "Amazon AWS Cloud") {
		t.Error("expected AWS to be flagged as gateway/cloud")
	}
	if detectGatewayHeuristic("1.2.3.4", "KDDI CORPORATION") {
		t.Error("expected residential ISP not to be flagged as gateway")
	}
}
