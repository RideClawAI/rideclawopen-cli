package integration

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestCLI_LoginThenFlightSearchUsesBearerToken(t *testing.T) {
	home := t.TempDir()
	token := "rdak_test_integration_token"

	login := exec.Command("go", "run", "../../cmd/rideclaw", "login", "--token", token, "--profile", "sandbox")
	login.Env = testEnv(home, "")
	if out, err := login.CombinedOutput(); err != nil {
		t.Fatalf("login failed: %v\n%s", err, out)
	}

	var gotAuth string
	var gotPath string
	var gotBody map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotPath = r.URL.Path
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Fatalf("decode request body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"message":"ok","data":{"flight_no":"RC100"},"request_id":"req_cli"}`))
	}))
	defer server.Close()

	search := exec.Command(
		"go", "run", "../../cmd/rideclaw",
		"flight", "search",
		"--trip-mode", "domestic",
		"--trip-type", "roundtrip",
		"--from", "PEK",
		"--to", "SHA",
		"--from-airport", "PKX",
		"--to-airport", "SHA",
		"--date", "2026-07-01",
		"--return-date", "2026-07-05",
		"--cabin-class", "business",
		"--airline", "CZ",
		"--flight-no", "CZ1234",
		"--depart-time-from", "08:00",
		"--depart-time-to", "12:00",
		"--page", "2",
		"--page-size", "30",
		"--sort-by", "duration",
		"--tag", "time_symmetric",
		"--adult", "2",
		"--child", "1",
		"--infant", "1",
		"-o", "json",
	)
	search.Env = testEnv(home, server.URL)
	out, err := search.CombinedOutput()
	if err != nil {
		t.Fatalf("flight search failed: %v\n%s", err, out)
	}

	if gotAuth != "Bearer "+token {
		t.Fatalf("Authorization = %q", gotAuth)
	}
	if gotPath != "/open/v1/flight/search" {
		t.Fatalf("path = %q", gotPath)
	}
	if gotBody["trip_mode"] != "domestic" || gotBody["trip_type"] != "roundtrip" {
		t.Fatalf("trip fields body = %#v", gotBody)
	}
	if gotBody["from_code"] != "PEK" || gotBody["to_code"] != "SHA" {
		t.Fatalf("request body = %#v", gotBody)
	}
	if gotBody["from_airport_code"] != "PKX" || gotBody["to_airport_code"] != "SHA" {
		t.Fatalf("airport fields body = %#v", gotBody)
	}
	if gotBody["return_date"] != "2026-07-05" || gotBody["cabin_class"] != "business" {
		t.Fatalf("date/cabin fields body = %#v", gotBody)
	}
	if gotBody["airline_code"] != "CZ" || gotBody["flight_no"] != "CZ1234" {
		t.Fatalf("flight filters body = %#v", gotBody)
	}
	if gotBody["depart_time_from"] != "08:00" || gotBody["depart_time_to"] != "12:00" {
		t.Fatalf("time filters body = %#v", gotBody)
	}
	if gotBody["page"].(float64) != 2 || gotBody["page_size"].(float64) != 30 {
		t.Fatalf("pagination body = %#v", gotBody)
	}
	if gotBody["sort_by"] != "duration" || gotBody["tag"] != "time_symmetric" {
		t.Fatalf("sort fields body = %#v", gotBody)
	}
	passengers := gotBody["passengers"].(map[string]any)
	if passengers["adult"].(float64) != 2 || passengers["child"].(float64) != 1 || passengers["infant"].(float64) != 1 {
		t.Fatalf("passengers = %#v", passengers)
	}
	if !strings.Contains(string(out), `"flight_no": "RC100"`) {
		t.Fatalf("output = %s", out)
	}
}

func TestCLI_HotelSearchSendsDestination(t *testing.T) {
	home := t.TempDir()
	token := "rdak_test_hotel_token"

	login := exec.Command("go", "run", "../../cmd/rideclaw", "login", "--token", token)
	login.Env = testEnv(home, "")
	if out, err := login.CombinedOutput(); err != nil {
		t.Fatalf("login failed: %v\n%s", err, out)
	}

	var gotBody map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Fatalf("decode request body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"message":"ok","data":{"total":1},"request_id":"req_hotel"}`))
	}))
	defer server.Close()

	search := exec.Command(
		"go", "run", "../../cmd/rideclaw",
		"hotel", "search",
		"--city", "深圳",
		"--destination", "东方科技大厦",
		"--checkin", "2026-06-24",
		"--checkout", "2026-06-25",
		"--adcode", "440300",
		"--longitude", "114.0579",
		"--latitude", "22.5431",
		"--room-count", "2",
		"--adult-count", "3",
		"--scene", "business",
		"--sort-by", "distance",
		"--page", "2",
		"--page-size", "20",
		"--min-price", "300",
		"--max-price", "1000",
		"--star-levels", "4,5",
		"--min-review-score", "4.5",
		"--hotel-brand", "希尔顿",
		"--max-distance-km", "5",
		"--has-wifi",
		"--has-parking",
		"--has-restaurant",
		"-o", "json",
	)
	search.Env = testEnv(home, server.URL)
	out, err := search.CombinedOutput()
	if err != nil {
		t.Fatalf("hotel search failed: %v\n%s", err, out)
	}

	if gotBody["destination"] != "东方科技大厦" {
		t.Fatalf("destination = %#v, body = %#v", gotBody["destination"], gotBody)
	}
	if gotBody["check_out"] != "2026-06-25" {
		t.Fatalf("check_out = %#v, body = %#v", gotBody["check_out"], gotBody)
	}
	if gotBody["adcode"] != "440300" || gotBody["scene"] != "business" || gotBody["sort_by"] != "distance" {
		t.Fatalf("top-level hotel fields body = %#v", gotBody)
	}
	if gotBody["longitude"].(float64) != 114.0579 || gotBody["latitude"].(float64) != 22.5431 {
		t.Fatalf("geo fields body = %#v", gotBody)
	}
	if gotBody["room_count"].(float64) != 2 || gotBody["adult_count"].(float64) != 3 {
		t.Fatalf("occupancy fields body = %#v", gotBody)
	}
	filters := gotBody["filters"].(map[string]any)
	if filters["min_price"].(float64) != 300 || filters["max_price"].(float64) != 1000 {
		t.Fatalf("price filters = %#v", filters)
	}
	starLevels := filters["star_levels"].([]any)
	if starLevels[0].(float64) != 4 || starLevels[1].(float64) != 5 {
		t.Fatalf("star filters = %#v", filters)
	}
	if filters["min_review_score"].(float64) != 4.5 || filters["hotel_brand"] != "希尔顿" {
		t.Fatalf("review/brand filters = %#v", filters)
	}
	if filters["max_distance_km"].(float64) != 5 || filters["has_wifi"] != true || filters["has_parking"] != true || filters["has_restaurant"] != true {
		t.Fatalf("facility filters = %#v", filters)
	}
	if !strings.Contains(string(out), `"total": 1`) {
		t.Fatalf("output = %s", out)
	}
}

func TestCLI_BusSearchSendsSchemaFields(t *testing.T) {
	home := t.TempDir()
	login := exec.Command("go", "run", "../../cmd/rideclaw", "login", "--token", "rdak_test_bus_token")
	login.Env = testEnv(home, "")
	if out, err := login.CombinedOutput(); err != nil {
		t.Fatalf("login failed: %v\n%s", err, out)
	}

	var gotBody map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Fatalf("decode request body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"message":"ok","data":{"total":1},"request_id":"req_bus"}`))
	}))
	defer server.Close()

	search := exec.Command(
		"go", "run", "../../cmd/rideclaw",
		"bus", "search",
		"--start-city-code", "440300",
		"--end-city-code", "440100",
		"--date", "2026-07-01",
		"--start-addr", "深圳北站",
		"--start-lng", "114.0286",
		"--start-lat", "22.6095",
		"--end-addr", "广州南站",
		"--end-lng", "113.2644",
		"--end-lat", "23.1291",
		"--dist-type", "1",
		"--sort-by", "distance",
		"--page", "2",
		"--page-size", "30",
	)
	search.Env = testEnv(home, server.URL)
	if out, err := search.CombinedOutput(); err != nil {
		t.Fatalf("bus search failed: %v\n%s", err, out)
	}

	if gotBody["start_city_code"] != "440300" || gotBody["end_city_code"] != "440100" {
		t.Fatalf("city fields body = %#v", gotBody)
	}
	if gotBody["date"] != "2026-07-01" || gotBody["start_addr"] != "深圳北站" || gotBody["end_addr"] != "广州南站" {
		t.Fatalf("address/date fields body = %#v", gotBody)
	}
	if gotBody["start_lng"].(float64) != 114.0286 || gotBody["start_lat"].(float64) != 22.6095 {
		t.Fatalf("start geo fields body = %#v", gotBody)
	}
	if gotBody["end_lng"].(float64) != 113.2644 || gotBody["end_lat"].(float64) != 23.1291 {
		t.Fatalf("end geo fields body = %#v", gotBody)
	}
	if gotBody["dist_type"].(float64) != 1 || gotBody["sort_by"] != "distance" {
		t.Fatalf("filter fields body = %#v", gotBody)
	}
	if gotBody["page"].(float64) != 2 || gotBody["page_size"].(float64) != 30 {
		t.Fatalf("pagination body = %#v", gotBody)
	}
}

func TestCLI_OrderCommandsUsePathOrderID(t *testing.T) {
	home := t.TempDir()
	login := exec.Command("go", "run", "../../cmd/rideclaw", "login", "--token", "rdak_test_order_token")
	login.Env = testEnv(home, "")
	if out, err := login.CombinedOutput(); err != nil {
		t.Fatalf("login failed: %v\n%s", err, out)
	}

	var paths []string
	var cancelBody map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.Method+" "+r.URL.Path)
		if r.Method == http.MethodPost {
			if err := json.NewDecoder(r.Body).Decode(&cancelBody); err != nil {
				t.Fatalf("decode request body: %v", err)
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"message":"ok","data":{"order_id":"RC1"},"request_id":"req_order"}`))
	}))
	defer server.Close()

	get := exec.Command("go", "run", "../../cmd/rideclaw", "order", "get", "--id", "RC1")
	get.Env = testEnv(home, server.URL)
	if out, err := get.CombinedOutput(); err != nil {
		t.Fatalf("order get failed: %v\n%s", err, out)
	}

	cancel := exec.Command("go", "run", "../../cmd/rideclaw", "order", "cancel", "--id", "RC1", "--reason", "行程变更")
	cancel.Env = testEnv(home, server.URL)
	if out, err := cancel.CombinedOutput(); err != nil {
		t.Fatalf("order cancel failed: %v\n%s", err, out)
	}

	if len(paths) != 2 || paths[0] != "GET /open/v1/order/RC1" || paths[1] != "POST /open/v1/order/RC1/cancel" {
		t.Fatalf("paths = %#v", paths)
	}
	if cancelBody["reason"] != "行程变更" {
		t.Fatalf("cancel body = %#v", cancelBody)
	}
}

func testEnv(home, baseURL string) []string {
	env := make([]string, 0, len(os.Environ())+2)
	for _, item := range os.Environ() {
		if strings.HasPrefix(item, "HOME=") ||
			strings.HasPrefix(item, "RIDECLAW_BASE_URL=") ||
			strings.HasPrefix(item, "RIDECLAW_TOKEN=") {
			continue
		}
		env = append(env, item)
	}
	env = append(env, "HOME="+home)
	if baseURL != "" {
		env = append(env, "RIDECLAW_BASE_URL="+baseURL)
	}
	return env
}
