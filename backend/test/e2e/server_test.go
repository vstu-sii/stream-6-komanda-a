package e2e

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestPublishAndRestart(t *testing.T) {
	temp := t.TempDir()
	binary := filepath.Join(temp, "event-server")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	build := exec.Command("go", "build", "-o", binary, "./cmd/server")
	build.Dir = "../.."
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build server: %v\n%s", err, output)
	}
	db := filepath.Join(temp, "events.sqlite")
	base, stop := startServer(t, binary, db)
	var cases struct {
		Cases []struct {
			SourceText string `json:"sourceText"`
		} `json:"cases"`
	}
	source, err := os.ReadFile("../../../testdata/et-1/announcements.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(source, &cases); err != nil {
		t.Fatal(err)
	}
	form := new(bytes.Buffer)
	writer := multipart.NewWriter(form)
	if err := writer.WriteField("text", cases.Cases[1].SourceText); err != nil {
		t.Fatal(err)
	}
	part, err := writer.CreateFormFile("image", "cover.png")
	if err != nil {
		t.Fatal(err)
	}
	cover, err := os.ReadFile("../../../testdata/et-1/cover.png")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(cover); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	result := request(t, "POST", base+"/api/events", "", writer.FormDataContentType(), form, 201)
	var created struct {
		ID        string            `json:"id"`
		EditToken string            `json:"editToken"`
		Revision  int               `json:"revision"`
		Previews  []json.RawMessage `json:"previews"`
	}
	if err := json.Unmarshal(result, &created); err != nil {
		t.Fatal(err)
	}
	if created.ID == "" || created.EditToken == "" || len(created.Previews) != 5 {
		t.Fatalf("creation returned id=%q, %d previews, token present=%v", created.ID, len(created.Previews), created.EditToken != "")
	}
	private := base + "/api/events/" + created.ID
	publicPath := "/api/public/events/" + created.ID
	request(t, "GET", base+publicPath, "", "", nil, 404)
	request(t, "GET", private, "", "", nil, 403)
	publish := fmt.Sprintf(`{"revision":%d}`, created.Revision)
	request(t, "POST", private+"/publish", created.EditToken, "application/json", bytes.NewBufferString(publish), 200)
	request(t, "POST", private+"/publish", created.EditToken, "application/json", bytes.NewBufferString(publish), 200)
	stop()
	restarted, _ := startServer(t, binary, db)
	var card struct {
		Date    string `json:"date"`
		Tariffs []struct {
			AmountMinor int64 `json:"amountMinor"`
		} `json:"tariffs"`
	}
	if err := json.Unmarshal(request(t, "GET", restarted+publicPath, "", "", nil, 200), &card); err != nil {
		t.Fatal(err)
	}
	if card.Date != "2026-12-18" || len(card.Tariffs) != 2 || card.Tariffs[0].AmountMinor != 250000 || card.Tariffs[1].AmountMinor != 200000 {
		t.Fatalf("incorrect published card after restart: %+v", card)
	}
	if got := request(t, "GET", restarted+publicPath+"/image", "", "", nil, 200); !bytes.Equal(got, cover) {
		t.Fatal("published cover changed after restart")
	}
}

func startServer(t *testing.T, binary, db string) (string, func()) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	listener.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cmd := exec.CommandContext(ctx, binary, "-addr", address, "-db", db)
	logfile, err := os.CreateTemp(t.TempDir(), "server-*.log")
	if err != nil {
		cancel()
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = logfile.Close() })
	cmd.Stderr = logfile
	if err := cmd.Start(); err != nil {
		cancel()
		t.Fatal(err)
	}
	stopped := false
	stop := func() {
		if !stopped {
			stopped = true
			cancel()
			_ = cmd.Wait()
		}
	}
	t.Cleanup(stop)
	base := "http://" + address
	client := &http.Client{Timeout: 250 * time.Millisecond}
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); {
		resp, err := client.Get(base + "/api/health")
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == 200 {
				return base, stop
			}
		}
		time.Sleep(25 * time.Millisecond)
	}
	output, _ := os.ReadFile(logfile.Name())
	t.Fatalf("server did not become ready: %s", output)
	return "", stop
}

func request(t *testing.T, method, url, token, contentType string, body io.Reader, want int) []byte {
	t.Helper()
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		t.Fatal(err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	client := &http.Client{Timeout: 5 * time.Second}
	response, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	data, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != want {
		t.Fatalf("%s %s: got %d, want %d", method, req.URL.Path, response.StatusCode, want)
	}
	return data
}
