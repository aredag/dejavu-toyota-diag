package main

import (
	"archive/zip"
	"bufio"
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"debug/pe"
	"embed"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"mytoyota/internal/ecumap"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed index.html field_tools.js dashboards.js engineering.js connection.js locale.js locales/*.json integrations.json j2534_worker_x86.bin j2534_worker_x64.bin
var assets embed.FS

const appVersion = "0.21.0-dev2"

type M = map[string]any
type Record struct {
	ID       string   `json:"id"`
	Source   string   `json:"source"`
	Sources  []string `json:"sources"`
	Session  string   `json:"session,omitempty"`
	Function string   `json:"function"`
	VIN      string   `json:"vin"`
	Date     any      `json:"date"`
	ECU      M        `json:"ecu"`
	Data     M        `json:"-"`
}
type Store struct {
	mu       sync.RWMutex
	Records  map[string]Record
	Archives map[string]string
	Errors   []string
	Root     string
	catalog  M
	diag     *DiagnosticLog
}

func obj(v any) M {
	if x, ok := v.(map[string]any); ok {
		return x
	}
	return M{}
}
func arr(v any) []any {
	if x, ok := v.([]any); ok {
		return x
	}
	return nil
}
func str(v any) string {
	if v == nil {
		return ""
	}
	return fmt.Sprint(v)
}
func num(v any) float64 {
	if x, ok := v.(float64); ok {
		return x
	}
	return 0
}
func decode(b []byte) (M, error) {
	var m M
	err := json.Unmarshal(bytes.TrimPrefix(b, []byte{0xef, 0xbb, 0xbf}), &m)
	return m, err
}
func digest(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
func gtseSession(member string) string {
	first, _, ok := strings.Cut(member, "/")
	if !ok || len(first) != 14 {
		return ""
	}
	for _, c := range first {
		if c < '0' || c > '9' {
			return ""
		}
	}
	return first
}

func (s *Store) ingest(path string) (int, error) {
	f, e := os.Open(path)
	if e != nil {
		return 0, e
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil {
		return 0, e
	}
	if st.Size() > 128<<20 {
		return 0, errors.New("archive >128 MiB")
	}
	raw, e := io.ReadAll(io.LimitReader(f, 128<<20))
	if e != nil {
		return 0, e
	}
	hash := digest(raw)
	z, e := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
	if e != nil {
		return 0, e
	}
	files := map[string]*zip.File{}
	var total uint64
	for _, f := range z.File {
		if f.UncompressedSize64 > 64<<20 {
			return 0, errors.New("member too large")
		}
		total += f.UncompressedSize64
		if total > 256<<20 {
			return 0, errors.New("expanded archive >256 MiB")
		}
		files[f.Name] = f
	}
	read := func(n string) (M, error) {
		f := files[n]
		if f == nil {
			return nil, os.ErrNotExist
		}
		r, e := f.Open()
		if e != nil {
			return nil, e
		}
		defer r.Close()
		b, e := io.ReadAll(io.LimitReader(r, 64<<20))
		if e != nil {
			return nil, e
		}
		return decode(b)
	}
	if _, e = read("fileInfo.json"); e != nil {
		return 0, fmt.Errorf("invalid GTSE: %w", e)
	}
	list := []Record{}
	for n := range files {
		if !strings.HasSuffix(n, "/data.json") {
			continue
		}
		d, e := read(n)
		if e != nil {
			return 0, e
		}
		v := obj(d["data"])
		if len(v) == 0 {
			continue
		}
		info, _ := read(strings.TrimSuffix(n, "data.json") + "info.json")
		vehicle, _ := read(strings.Split(n, "/")[0] + "/vehicleInfo.json")
		vin := str(v["vin"])
		if vin == "" {
			vin = str(vehicle["vin"])
		}
		b, _ := json.Marshal(d)
		list = append(list, Record{ID: digest(append([]byte(n+"\n"), b...)), Source: filepath.Base(path), Sources: []string{filepath.Base(path)}, Session: gtseSession(n), Function: str(d["functionId"]), VIN: vin, Date: info["date"], ECU: obj(v["ecuInfo"]), Data: v})
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	count := 0
	for _, r := range list {
		if existing, ok := s.Records[r.ID]; ok {
			if !containsSource(existing, r.Source) {
				existing.Sources = append(existing.Sources, r.Source)
				s.Records[r.ID] = existing
			}
		} else {
			s.Records[r.ID] = r
			count++
		}
	}
	s.Archives[hash] = filepath.Base(path)
	return count, nil
}
func (s *Store) scan(dir string) M {
	n, f := 0, 0
	errs := []string{}
	err := filepath.WalkDir(dir, func(p string, d os.DirEntry, e error) error {
		if e != nil {
			errs = append(errs, e.Error())
			return nil
		}
		if !d.IsDir() && strings.EqualFold(filepath.Ext(p), ".gtse") {
			f++
			k, e := s.ingest(p)
			if e != nil {
				errs = append(errs, filepath.Base(p)+": "+e.Error())
			} else {
				n += k
			}
		}
		return nil
	})
	if err != nil {
		errs = append(errs, err.Error())
	}
	s.mu.Lock()
	s.Errors = errs
	s.mu.Unlock()
	if s.diag != nil {
		s.diag.add("INFO", "GTSE_SCAN", "GTSE", fmt.Sprintf("Проверено файлов: %d; новых записей: %d", f, n), "", dir)
		for _, err := range errs {
			s.diag.add("WARN", "GTSE_SCAN_ERROR", "GTSE", err, "Проверить путь, права доступа или целостность GTSE; повторить импорт.", dir)
		}
	}
	return M{"files": f, "newRecords": n, "errors": errs}
}
func (s *Store) snapshot() M {
	s.mu.RLock()
	defer s.mu.RUnlock()
	rs := []Record{}
	signals, samples := 0, 0
	for _, r := range s.Records {
		rs = append(rs, r)
		signals += len(arr(r.Data["signalInfoList"]))
		for _, v := range arr(r.Data["signalDataList"]) {
			samples += len(arr(obj(v)["dataList"]))
		}
	}
	sort.Slice(rs, func(i, j int) bool {
		a, _ := json.Marshal(rs[i].Date)
		b, _ := json.Marshal(rs[j].Date)
		return string(a) < string(b)
	})
	return M{"records": rs, "archives": len(s.Archives), "signals": signals, "samples": samples, "errors": s.Errors, "catalog": s.catalog}
}
func (s *Store) record(id string) (Record, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.Records[id]
	return r, ok
}
func loadJSON(path string) any {
	b, e := os.ReadFile(path)
	if e != nil {
		return nil
	}
	var x any
	if json.Unmarshal(bytes.TrimPrefix(b, []byte{0xef, 0xbb, 0xbf}), &x) != nil {
		return nil
	}
	return x
}
func loadCSV(path string) [][]string {
	f, e := os.Open(path)
	if e != nil {
		return nil
	}
	defer f.Close()
	r := csv.NewReader(f)
	v, _ := r.ReadAll()
	return v
}
func gtsDir() string {
	p := os.Getenv("PUBLIC")
	if p == "" {
		p = `C:\Users\Public`
	}
	return filepath.Join(p, "Documents", "GTSPlus", "UserData")
}
func driver(root string) string {
	selection := loadAdapterSelection(root)
	if selection.Explicit && selection.Path != "" {
		if _, ok := registeredAdapter(selection.Path); ok {
			return selection.Path
		}
	}
	return defaultDriver(root)
}

func defaultDriver(root string) string {
	candidates := driverCandidates(root)
	for _, p := range candidates {
		f, e := pe.Open(p)
		if e != nil {
			continue
		}
		ok := f.Machine == pe.IMAGE_FILE_MACHINE_I386
		f.Close()
		if ok {
			return p
		}
	}
	if registered := firstRegisteredDriver(arr(registeredDrivers()["drivers"])); registered != "" {
		return registered
	}
	return candidates[0]
}

type Link struct {
	workerCommand  func(string) (*exec.Cmd, error)
	connectTimeout time.Duration
	mu             sync.Mutex
	root           string
	state          string
	mode           string
	cmd            *exec.Cmd
	input          io.WriteCloser
	events         []M
	values         map[string]M
	record         *os.File
	recordName     string
	recordBytes    int64
	generation     uint64
	last           string
	started        time.Time
	heartbeat      time.Time
	attempt        int
	auto           bool
	stopping       bool
	diag           *DiagnosticLog
}

func (l *Link) event(m M) {
	m["time"] = time.Now().Format(time.RFC3339Nano)
	if l.diag != nil && str(m["event"]) != "sample" {
		level := "INFO"
		code := "VCI_" + strings.ToUpper(str(m["event"]))
		message := str(m["message"])
		action := str(m["action"])
		if str(m["event"]) == "error" {
			level = "ERROR"
			if action == "" {
				action = "Проверить питание и соединение Autel, закрыть GTS+, выполнить проверку VCI и Reconnect."
			}
		}
		if str(m["event"]) == "reconnect" {
			level = "WARN"
			message = fmt.Sprintf("Повторное подключение через %v с (попытка %v/3)", m["delaySeconds"], m["attempt"])
		}
		if message == "" {
			message = str(m["operation"])
			if message == "" {
				message = str(m["event"])
			}
			if m["code"] != nil {
				message += fmt.Sprintf(": код %v", m["code"])
			}
		}
		if m["code"] != nil && num(m["code"]) != 0 {
			level = "WARN"
		}
		l.diag.add(level, code, "J2534", message, action, m)
	}
	l.events = append(l.events, m)
	if len(l.events) > 500 {
		l.events = l.events[len(l.events)-500:]
	}
	if str(m["event"]) == "sample" {
		l.values[str(m["name"])] = m
	}
	if l.record != nil {
		b, _ := json.Marshal(m)
		line := append(b, '\n')
		if l.recordBytes+int64(len(line)) > replayLimit {
			l.diag.add("WARN", "RECORD_LIMIT", "Recording", "Запись достигла предела 32 МиБ", "Экспортировать сохранённый файл", l.recordName)
			l.closeRecordingLocked()
			return
		}
		n, err := l.record.Write(line)
		l.recordBytes += int64(n)
		if err != nil {
			l.last = "Ошибка записи телеметрии: " + err.Error()
			l.diag.add("ERROR", "RECORD_WRITE", "Recording", l.last, "Проверить свободное место и права записи.", l.recordName)
			l.closeRecordingLocked()
		}
	}
}
func (l *Link) view() M {
	l.mu.Lock()
	defer l.mu.Unlock()
	ev := append([]M{}, l.events...)
	vs := []M{}
	for _, v := range l.values {
		vs = append(vs, v)
	}
	sort.Slice(vs, func(i, j int) bool { return str(vs[i]["name"]) < str(vs[j]["name"]) })
	selected := resolvedAdapter(l.root)
	connectionType := selected.ConnectionType
	if connectionType == "" {
		connectionType = "unknown"
	}
	return M{"state": l.state, "mode": l.mode, "events": ev, "probe": latestProbe(ev), "values": vs, "recording": l.record != nil, "recordName": l.recordName, "last": l.last, "auto": l.auto, "attempt": l.attempt, "driver": driver(l.root), "adapterConnectionType": connectionType, "adapterConnectionSource": map[bool]string{true: "user_selected", false: "unknown"}[connectionType != "unknown"]}
}
func (l *Link) start(mode string, auto bool) error {
	return l.startWithRecording(mode, auto, false)
}

func (l *Link) startWithRecording(mode string, auto, record bool) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if strings.HasPrefix(mode, "ecu:") || strings.HasPrefix(mode, "ecu-check:") || mode == "toyota" || mode == "toyota-scan" {
		if !routeProfileMatches(l.root) {
			return errors.New("Toyota ECU route checks are scoped to the FAW China Corolla Cross Hybrid 2026 profile; select and verify the matching vehicle profile first")
		}
	}
	if _, ok := ecumap.ForMode(mode); !ok && len(ecumap.CandidatePlan(mode)) == 0 && mode != "probe" && mode != "obd" && mode != "obd-identify" && mode != "obd-health" && mode != "toyota" && mode != "toyota-scan" {
		return errors.New("invalid mode")
	}
	if l.cmd != nil || l.state == "Reconnecting" {
		return errors.New("connection already active")
	}
	l.generation++
	l.attempt = 0
	l.auto = auto
	l.mode = mode
	l.last = ""
	if mode != "probe" {
		l.recordName = ""
	}
	if mode != "probe" && record {
		if err := l.openRecordingLocked(); err != nil {
			return err
		}
	}
	if err := l.launchLocked(); err != nil {
		l.event(M{"event": "error", "message": err.Error(), "reason": "START_FAILED"})
		l.closeRecordingLocked()
		return err
	}
	return nil
}
func (l *Link) autelCommand(mode string) (*exec.Cmd, error) {
	if runtime.GOOS != "windows" {
		l.state = "Offline"
		return nil, errors.New("J2534 is Windows only")
	}
	if err := checkGTSClosed(); err != nil {
		return nil, err
	}
	d := driver(l.root)
	if _, e := os.Stat(d); e != nil {
		l.state = "Offline"
		return nil, fmt.Errorf("Не найден выбранный J2534 DLL: %s. Установите оригинальный пакет драйвера адаптера либо выберите другой обнаруженный драйвер", d)
	}
	pef, err := pe.Open(d)
	if err != nil {
		return nil, fmt.Errorf("Некорректный PE-файл J2534: %s: %w", d, err)
	}
	machine := pef.Machine
	pef.Close()
	architecture := ""
	switch machine {
	case pe.IMAGE_FILE_MACHINE_I386:
		architecture = "x86"
	case pe.IMAGE_FILE_MACHINE_AMD64:
		architecture = "x64"
	default:
		return nil, fmt.Errorf("Архитектура J2534 DLL 0x%04X не поддерживается; доступны x86 и x64", machine)
	}
	p, err := extractWorkerArchitecture(architecture)
	if err != nil {
		return nil, fmt.Errorf("Не удалось подготовить встроенный J2534 worker: %w", err)
	}
	cmd := exec.Command(p, mode, d)
	cmd.Dir = l.root
	configureChild(cmd)
	return cmd, nil
}
func (l *Link) launchLocked() error {
	command := l.workerCommand
	if command == nil {
		command = l.autelCommand
	}
	cmd, err := command(l.mode)
	if err != nil {
		return err
	}
	out, e := cmd.StdoutPipe()
	if e != nil {
		return e
	}
	in, e := cmd.StdinPipe()
	if e != nil {
		return e
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if e = cmd.Start(); e != nil {
		removeExtractedWorker(cmd.Path)
		l.state = "Offline"
		return e
	}
	l.cmd = cmd
	l.input = in
	l.state = "Connecting"
	l.stopping = false
	l.values = map[string]M{}
	l.started = time.Now()
	l.heartbeat = l.started
	l.event(M{"event": "connection", "message": "Worker started", "mode": l.mode})
	g := l.generation
	go func() {
		scan := bufio.NewScanner(out)
		scan.Buffer(make([]byte, 4096), 1<<20)
		for scan.Scan() {
			var m M
			if json.Unmarshal(scan.Bytes(), &m) != nil {
				continue
			}
			l.mu.Lock()
			if l.generation == g {
				l.heartbeat = time.Now()
				if str(m["event"]) == "obd_identity_result" {
					public, storeErr := storeOBDIdentity(l.root, m)
					m = public
					m["event"] = "obd_identity_result"
					if storeErr != nil {
						m["storageStatus"] = "failed"
					} else {
						m["storageStatus"] = "saved_locally"
					}
				}
				l.event(m)
				switch str(m["event"]) {
				case "ready":
					l.state = "Connected"
				case "toyota_scan_start":
					l.state = "Connected"
				case "obd_identity_result":
					l.state = "Identity complete"
				case "toyota_frame":
					if m["state"] == "reply" {
						l.state = "Connected"
					}
				case "error":
					l.last = str(m["message"])
				case "version":
					if l.mode == "probe" {
						l.state = "Probing"
					}
				}
			}
			l.mu.Unlock()
		}
		e := cmd.Wait()
		removeExtractedWorker(cmd.Path)
		l.mu.Lock()
		defer l.mu.Unlock()
		if l.generation != g {
			return
		}
		l.cmd = nil
		l.input = nil
		stopped := l.stopping
		l.stopping = false
		l.event(M{"event": "connection", "message": "Worker exited", "error": str(e)})
		if e != nil && !stopped {
			if l.last == "" {
				l.last = "Процесс J2534 неожиданно завершился: " + e.Error()
			}
			l.event(M{"event": "error", "message": l.last, "stderr": stderr.String()})
		}
		if l.mode == "obd" && l.auto && !stopped && e != nil && l.attempt < 3 {
			l.attempt++
			delay := time.Duration(1<<l.attempt) * time.Second
			l.state = "Reconnecting"
			l.event(M{"event": "reconnect", "delaySeconds": int(delay.Seconds()), "attempt": l.attempt})
			go func() {
				time.Sleep(delay)
				l.mu.Lock()
				defer l.mu.Unlock()
				if l.generation != g || l.state != "Reconnecting" {
					return
				}
				if err := l.launchLocked(); err != nil {
					l.last = err.Error()
					l.state = "Offline"
					l.event(M{"event": "error", "message": err.Error()})
					l.closeRecordingLocked()
				}
			}()
			return
		}
		if l.mode == "probe" && e == nil && !stopped {
			l.state = "Probe complete"
		} else {
			l.state = "Offline"
		}
		l.closeRecordingLocked()
	}()
	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for range ticker.C {
			l.mu.Lock()
			active := l.cmd == cmd && l.generation == g && !l.stopping
			limit, last := 25*time.Second, l.started
			if l.connectTimeout > 0 {
				limit = l.connectTimeout
			}
			if l.state == "Connected" {
				limit, last = 15*time.Second, l.heartbeat
			}
			expired := active && time.Since(last) >= limit
			if expired {
				l.last = fmt.Sprintf("J2534 worker не отвечает (%s)", limit)
				l.event(M{"event": "error", "message": l.last, "reason": "WORKER_TIMEOUT"})
				cmd.Process.Kill()
			}
			l.mu.Unlock()
			if !active || expired {
				return
			}
		}
	}()
	return nil
}
func (l *Link) closeRecordingLocked() {
	if l.record != nil {
		l.record.Close()
		l.record = nil
	}
}
func (l *Link) stop() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.auto = false
	if l.state == "Reconnecting" {
		l.generation++
		l.state = "Offline"
		l.closeRecordingLocked()
		return
	}
	if l.cmd == nil {
		l.state = "Offline"
		l.closeRecordingLocked()
		return
	}
	l.state = "Disconnecting"
	l.stopping = true
	cmd := l.cmd
	if l.input != nil {
		l.input.Close()
	}
	go func() {
		time.Sleep(4 * time.Second)
		l.mu.Lock()
		defer l.mu.Unlock()
		if l.cmd == cmd {
			cmd.Process.Kill()
		}
	}()
}
func (l *Link) finishRecordingLocked(reason string) {
	if l.record == nil {
		return
	}
	l.event(M{"event": "recording_end", "reason": reason})
	l.closeRecordingLocked()
}
func (l *Link) finishRecording(reason string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.finishRecordingLocked(reason)
}
func (l *Link) toggleRecord(enable bool) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !enable {
		l.finishRecordingLocked("Запись остановлена пользователем")
		return nil
	}
	if l.state != "Connected" {
		return errors.New("connect first")
	}
	return l.openRecordingLocked()
}
func (l *Link) openRecordingLocked() error {
	if l.record != nil {
		return nil
	}
	dir := filepath.Join(l.root, "recordings")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	p := filepath.Join(dir, time.Now().Format("20060102-150405.000")+"-obd.jsonl")
	f, e := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	l.record = f
	l.recordName = p
	l.recordBytes = 0
	selection := resolvedAdapter(l.root)
	connectionType, connectionSource := selection.ConnectionType, "user_selected"
	if connectionType == "" || connectionType == "unknown" {
		connectionType, connectionSource = "unknown", "unknown"
	}
	l.event(M{"event": "recording_context", "driverPath": driver(l.root), "probe": latestProbe(l.events), "adapterConnectionType": connectionType, "adapterConnectionSource": connectionSource})
	l.event(M{"event": "recording", "mode": l.mode})
	return nil
}
func main() {
	rootArg := flag.String("data-root", "", "application directory")
	noBrowser := flag.Bool("no-browser", false, "do not open UI")
	flag.Parse()
	exe, _ := os.Executable()
	root := filepath.Dir(exe)
	if *rootArg != "" {
		root = *rootArg
	}
	root, _ = filepath.Abs(root)
	diag := newDiagnosticLog(root)
	diag.add("INFO", "APP_START", "Runtime", "MyToyotaDiagnostics portable "+appVersion, "", root)
	logChecks(diag, root)
	s := &Store{Records: map[string]Record{}, Archives: map[string]string{}, Root: root, catalog: M{}, diag: diag}
	cat := filepath.Join(root, "data", "catalog")
	for _, n := range []string{"vehicle-profile", "ecu-catalog", "health-check-2026-12-05", "gtsr-summary", "gtsr-activity", "inventory", "adapter-capabilities"} {
		s.catalog[n] = loadJSON(filepath.Join(cat, n+".json"))
		if s.catalog[n] == nil {
			diag.add("WARN", "CATALOG_INVALID", "Offline", "Не удалось загрузить "+n+".json", "Восстановить исходный JSON из архива.", filepath.Join(cat, n+".json"))
		}
	}
	s.scan(filepath.Join(root, "data", "raw", "gtse"))
	did := loadCSV(filepath.Join(cat, "observed-did.csv"))
	link := &Link{root: root, state: "Offline", values: map[string]M{}, diag: diag}
	token := make([]byte, 24)
	if _, e := rand.Read(token); e != nil {
		log.Fatal(e)
	}
	prefix := "/" + hex.EncodeToString(token) + "/"
	ln, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		log.Fatal(e)
	}
	host := ln.Addr().String()
	url := "http://" + host + prefix
	write := func(w http.ResponseWriter, x any) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		json.NewEncoder(w).Encode(x)
	}
	mux := http.NewServeMux()
	mux.HandleFunc(prefix, func(w http.ResponseWriter, r *http.Request) {
		if r.Host != host {
			http.Error(w, "invalid host", 403)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		p := strings.TrimPrefix(r.URL.Path, prefix)
		if r.Method != "GET" && r.Header.Get("Origin") != "http://"+host {
			http.Error(w, "invalid origin", 403)
			return
		}
		switch p {
		case "":
			if r.Method != "GET" {
				http.Error(w, "method", 405)
				return
			}
			b, _ := assets.ReadFile("index.html")
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(b)
		case "connection.js":
			b, _ := assets.ReadFile("connection.js")
			w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
			w.Write(b)
		case "engineering.js":
			b, _ := assets.ReadFile("engineering.js")
			w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
			w.Write(b)
		case "dashboards.js":
			b, _ := assets.ReadFile("dashboards.js")
			w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
			w.Write(b)
		case "field_tools.js":
			b, _ := assets.ReadFile("field_tools.js")
			w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
			w.Write(b)
		case "locale.js":
			b, _ := assets.ReadFile("locale.js")
			w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
			w.Write(b)
		case "locales/index.json", "locales/en.json", "locales/ru.json":
			b, _ := assets.ReadFile(p)
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.Write(b)
		case "api/diagnostic-tabs":
			path := filepath.Join(root, "data", "ui-diagnostic-tabs.json")
			if r.Method == "POST" {
				var request struct {
					Visible *bool `json:"visible"`
				}
				if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&request); err != nil || request.Visible == nil {
					http.Error(w, "Некорректная настройка", 400)
					return
				}
				if err := saveDiagnosticTabs(root, *request.Visible); err != nil {
					http.Error(w, err.Error(), 500)
					return
				}
				write(w, M{"visible": *request.Visible})
				return
			}
			write(w, M{"visible": obj(loadJSON(path))["visible"] != false})
		case "api/ui-layout":
			path := filepath.Join(root, "data", "ui-layout.json")
			if r.Method == "POST" {
				var request struct {
					Collapsed *bool  `json:"collapsed"`
					Language  string `json:"language"`
				}
				if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&request); err != nil || (request.Collapsed == nil && request.Language == "") {
					http.Error(w, "Некорректная настройка", 400)
					return
				}
				if request.Language != "" && !validUILanguage(request.Language) {
					http.Error(w, "Unsupported language", 400)
					return
				}
				previous := obj(loadJSON(path))
				collapsed := previous["collapsed"] == true
				if request.Collapsed != nil {
					collapsed = *request.Collapsed
				}
				language := str(previous["language"])
				if !validUILanguage(language) {
					language = "en"
				}
				if request.Language != "" {
					language = request.Language
				}
				payload, _ := json.Marshal(M{"collapsed": collapsed, "language": language})
				if _, err := saveImport(filepath.Dir(path), filepath.Base(path), payload); err != nil {
					http.Error(w, err.Error(), 500)
					return
				}
				write(w, M{"collapsed": collapsed, "language": language})
				return
			}
			if r.Method != "GET" {
				http.Error(w, "method", 405)
				return
			}
			settings := obj(loadJSON(path))
			language := str(settings["language"])
			if !validUILanguage(language) {
				language = "en"
			}
			write(w, M{"collapsed": settings["collapsed"] == true, "language": language})
		case "api/outing-files":
			write(w, M{"gtse": gtseFiles(root), "sources": sessionSources(root)})
		case "api/outing-preview", "api/outing-zip":
			if r.Method != "POST" {
				http.Error(w, "method", 405)
				return
			}
			var selection outingSelection
			if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&selection); err != nil {
				http.Error(w, "Некорректный состав пакета", 400)
				return
			}
			var log []byte
			if selection.Log {
				var err error
				log, err = diag.exportGlobal()
				if err != nil {
					http.Error(w, err.Error(), 500)
					return
				}
			}
			active := ""
			if v := link.view(); v["recording"] == true {
				active = filepath.Base(str(v["recordName"]))
			}
			files, err := outingFiles(root, selection, log, active)
			if err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			if !selection.Anonymous {
				enrichOutingFiles(files, s)
			}
			if selection.Anonymous {
				files, err = anonymousOutingFiles(root, selection, s)
				if err != nil {
					http.Error(w, err.Error(), 400)
					return
				}
			}
			if p == "api/outing-preview" {
				write(w, files)
				return
			}
			if len(files) == 0 {
				http.Error(w, "Выберите файлы для архива", 400)
				return
			}
			data, err := makeOutingZIPWithMode(files, selection.Anonymous)
			if err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			w.Header().Set("Content-Type", "application/zip")
			w.Header().Set("Content-Disposition", `attachment; filename="mytoyota-outing.zip"`)
			w.Write(data)
		case "api/overview":
			write(w, s.snapshot())
		case "api/vehicle-profile":
			profilePath := filepath.Join(root, "data", "catalog", "vehicle-profile.json")
			if r.Method == "GET" {
				write(w, M{"profile": loadJSON(profilePath), "routeProfileMatches": routeProfileMatches(root)})
				return
			}
			if r.Method != "POST" {
				http.Error(w, "method", 405)
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, vehicleProfileLimit)
			decoder := json.NewDecoder(r.Body)
			decoder.DisallowUnknownFields()
			var request vehicleProfileInput
			if err := decoder.Decode(&request); err != nil {
				http.Error(w, "Invalid vehicle profile", 400)
				return
			}
			if err := validateVehicleProfileRequest(request); err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			var trailing any
			if err := decoder.Decode(&trailing); err != io.EOF {
				http.Error(w, "Invalid vehicle profile", 400)
				return
			}
			profile, err := saveVehicleProfile(root, request)
			if err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
			s.mu.Lock()
			s.catalog["vehicle-profile"] = profile
			s.mu.Unlock()
			write(w, M{"profile": profile, "routeProfileMatches": routeProfileMatches(root)})
		case "api/record":
			r0, ok := s.record(r.URL.Query().Get("id"))
			if !ok {
				http.NotFound(w, r)
				return
			}
			write(w, M{"record": r0, "data": r0.Data})
		case "api/did":
			write(w, did)
		case "api/ddb":
			write(w, ddbOverview(root))
		case "api/engineering-ddb-table":
			q := r.URL.Query()
			v, e := engineeringDDBTable(root, q.Get("name"), q.Get("table"))
			if e != nil {
				http.Error(w, e.Error(), 400)
				return
			}
			write(w, v)
		case "api/engineering-log":
			q := r.URL.Query()
			offset := 0
			var e error
			if q.Get("offset") != "" {
				offset, e = strconv.Atoi(q.Get("offset"))
				if e != nil {
					http.Error(w, "Некорректное смещение", 400)
					return
				}
			}
			v, e := engineeringRows(root, q.Get("kind"), q.Get("name"), q.Get("q"), q.Get("time"), q.Get("ecu"), q.Get("direction"), q.Get("type"), q.Get("status"), q.Get("layer"), offset)
			if e != nil {
				http.Error(w, e.Error(), 400)
				return
			}
			write(w, v)
		case "api/trace-decode":
			if r.Method != "POST" {
				http.Error(w, "method", 405)
				return
			}
			var request struct {
				Hex string `json:"hex"`
			}
			r.Body = http.MaxBytesReader(w, r.Body, 4096)
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				http.Error(w, "Некорректный запрос", 400)
				return
			}
			write(w, traceDecodeHex(request.Hex))
		case "api/trace-isotp":
			if r.Method != "POST" {
				http.Error(w, "method", 405)
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
			var request struct {
				Frames []offlineISOTPFrame `json:"frames"`
			}
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				http.Error(w, "Некорректная трасса ISO-TP", 400)
				return
			}
			result, err := parseOfflineISOTPTrace(request.Frames)
			if err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			write(w, result)
		case "api/signal-import":
			if r.Method != "POST" {
				http.Error(w, "method", 405)
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, 8<<20)
			if err := r.ParseMultipartForm(1 << 20); err != nil {
				http.Error(w, "CSV превышает 8 МиБ или не читается", 400)
				return
			}
			defer r.MultipartForm.RemoveAll()
			file, _, err := r.FormFile("file")
			if err != nil {
				http.Error(w, "Выберите CSV", 400)
				return
			}
			defer file.Close()
			count, err := importOBDbCSV(root, file, r.FormValue("sourceUrl"), r.FormValue("commit"), r.FormValue("license"))
			if err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			write(w, M{"imported": count, "status": "candidate"})
		case "api/signal-import-obdb":
			if r.Method != "POST" {
				http.Error(w, "method", 405)
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, 16<<20)
			if err := r.ParseMultipartForm(1 << 20); err != nil {
				http.Error(w, "OBDb JSON превышает 16 МиБ или не читается", 400)
				return
			}
			defer r.MultipartForm.RemoveAll()
			file, _, err := r.FormFile("file")
			if err != nil {
				http.Error(w, "Выберите OBDb JSON", 400)
				return
			}
			defer file.Close()
			count, err := importOBDbJSON(root, file, r.FormValue("sourceUrl"), r.FormValue("commit"), r.FormValue("license"))
			if err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			write(w, M{"imported": count, "status": "candidate"})
		case "api/toyo-catalog":
			if r.Method == "GET" {
				write(w, toyoCatalogInfo(root))
				return
			}
			if r.Method != "POST" {
				http.Error(w, "method", 405)
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, 2048)
			var request toyoCatalogRequest
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				http.Error(w, "Некорректный запрос каталога Toyota", 400)
				return
			}
			result, err := runToyoCatalog(root, request)
			if err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			write(w, result)
		case "api/ddb-preview":
			v, e := ddbPreview(root, r.URL.Query().Get("name"), r.URL.Query().Get("table"), r.URL.Query().Get("page"))
			if e != nil {
				http.Error(w, e.Error(), 400)
				return
			}
			write(w, v)
		case "api/core-research":
			write(w, loadJSON(filepath.Join(root, "data", "research", "core-inventory.json")))
		case "api/signal-index":
			write(w, s.signalIndex())
		case "api/signal-definitions":
			write(w, loadSignalDefinitions(root))
		case "api/vehicle-evidence":
			dir := filepath.Join(root, "data", "research")
			review := obj(loadJSON(filepath.Join(dir, "diagnostic-review-20261206.json")))
			transport := obj(loadJSON(filepath.Join(dir, "gtsr-review-20261206.json")))
			health := obj(obj(healthCache(root)["cache"])["data"])
			write(w, M{"review": review, "transport": transport, "latestHealth": M{
				"time": health["pcTime"], "dtc": health["dtcTotalCount"], "ecus": len(arr(health["ecu"])),
				"can": health["CANBusCheck"], "tpms": health["tirePressure"],
			}})
		case "api/toyota-evidence":
			write(w, loadJSON(filepath.Join(root, "data", "research", "hv-current-evidence.json")))
		case "api/health-simulator":
			scenario := r.URL.Query().Get("scenario")
			result, err := simulateHealth(obj(s.catalog["ecu-catalog"]), scenario)
			if err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			write(w, result)
		case "api/ecu-plan":
			id, err := strconv.Atoi(r.URL.Query().Get("id"))
			if err != nil {
				http.Error(w, "Invalid ECU ID", 400)
				return
			}
			write(w, ecumap.Candidates(id))
		case "api/ecu-routes":
			write(w, M{"source": ecumap.Source, "routes": ecumap.Routes(), "routeProfileMatches": routeProfileMatches(root), "hypotheses": loadJSON(filepath.Join(root, "data", "research", "ecu-route-hypotheses.json"))})
		case "api/integrations":
			body, err := assets.ReadFile("integrations.json")
			if err != nil {
				http.Error(w, "Integration registry unavailable", http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			_, _ = w.Write(body)
		case "api/coverage":
			v, err := s.coverage(r.URL.Query().Get("report"), r.URL.Query().Get("health"), r.URL.Query().Get("signals") == "1", r.URL.Query().Get("gtse"))
			if err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			write(w, v)
		case "api/preflight":
			write(w, preflight(root, link))
		case "api/session-sources":
			write(w, sessionSources(root))
		case "api/compare-signals":
			left, lOK := s.record(r.URL.Query().Get("left"))
			right, rOK := s.record(r.URL.Query().Get("right"))
			if !lOK || !rOK {
				http.NotFound(w, r)
				return
			}
			write(w, compareSignals(left, right))
		case "api/health-record":
			path := healthPath(root, r.URL.Query().Get("name"))
			if path == "" {
				http.NotFound(w, r)
				return
			}
			v, _, err := readHealth(path, profileVIN(root))
			if err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			write(w, M{"cache": v, "path": path, "historical": true})
		case "api/health-import":
			if r.Method != "POST" {
				http.Error(w, "method", 405)
				return
			}
			b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, healthLimit))
			if err != nil {
				http.Error(w, "Health Check превышает 16 МБ или не читается", 400)
				return
			}
			_, _, err = parseHealth(b, profileVIN(root))
			if err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			name, err := saveImport(filepath.Join(root, "data", "raw", "health"), "import-"+digest(b)+".json", b)
			if err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
			write(w, M{"name": name})
		case "api/diagnostic-package":
			write(w, diagnosticPackage(root, diag, link, r.URL.Query().Get("includeLog") == "1"))
		case "api/health-cache":
			write(w, healthCache(root))
		case "api/global-log":
			data, err := diag.exportGlobal()
			if err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
			w.Header().Set("Content-Type", "application/x-ndjson")
			w.Header().Set("Content-Disposition", "attachment; filename=\"mytoyota-global.jsonl\"")
			w.Write(data)
		case "api/diagnostics":
			write(w, M{"checks": checks(root), "log": diag.view()})
		case "api/drivers":
			v := registeredDrivers()
			v["selected"] = resolvedAdapter(root)
			write(w, v)
		case "api/driver-selection":
			if r.Method == "POST" {
				if view := link.view(); view["state"] != "Offline" && view["state"] != "Probe complete" {
					http.Error(w, "Остановите текущий сеанс перед сменой J2534 драйвера", 409)
					return
				}
				var request struct {
					Path string `json:"path"`
				}
				r.Body = http.MaxBytesReader(w, r.Body, 4096)
				if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
					http.Error(w, "Некорректный запрос выбора драйвера", 400)
					return
				}
				selection, err := saveAdapterSelection(root, request.Path)
				if err != nil {
					diag.add("WARN", "J2534_SELECTION", "Adapter", err.Error(), "Выберите DLL, зарегистрированную как J2534 04.04 и с PE x86/x64.", request.Path)
					http.Error(w, err.Error(), 400)
					return
				}
				write(w, M{"selected": selection})
				return
			}
			write(w, M{"selected": resolvedAdapter(root)})
		case "api/driver-transport":
			if r.Method == "POST" {
				if view := link.view(); view["state"] != "Offline" && view["state"] != "Probe complete" {
					http.Error(w, "Stop the current session before changing adapter connection metadata", 409)
					return
				}
				var request struct {
					Type string `json:"type"`
				}
				r.Body = http.MaxBytesReader(w, r.Body, 4096)
				if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
					http.Error(w, "Invalid adapter connection type", 400)
					return
				}
				selection, err := saveAdapterConnectionType(root, request.Type)
				if err != nil {
					http.Error(w, err.Error(), 400)
					return
				}
				write(w, M{"selected": selection})
				return
			}
			write(w, M{"selected": resolvedAdapter(root)})
		case "api/gtsr":
			name := r.URL.Query().Get("name")
			if name == "" {
				write(w, gtsrNames(root))
				return
			}
			report, err := loadGTSR(root, name)
			if err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			write(w, report)
		case "api/gtsr-window":
			query := r.URL.Query()
			first, a := strconv.ParseInt(query.Get("from"), 10, 64)
			last, b := strconv.ParseInt(query.Get("to"), 10, 64)
			address := query.Get("address")
			if a != nil || b != nil || first < 0 || last < first || last-first > 24*60*60*1000 || len(address) < 8 || len(address) > 13 {
				http.Error(w, "Некорректное окно GTSR", 400)
				return
			}
			report, err := loadGTSRFiltered(root, query.Get("name"), func(can, stamp string) bool {
				if can != address {
					return false
				}
				captured, err := time.Parse("2006-1-2 15:04:05.000", stamp)
				return err == nil && captured.UnixMilli() >= first && captured.UnixMilli() <= last
			})
			if err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			write(w, report)
		case "api/gtsr-import":
			if r.Method != "POST" {
				http.Error(w, "method", 405)
				return
			}
			data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxGTSR))
			if err != nil {
				http.Error(w, "Файл GTSR превышает 32 МБ или не читается", 400)
				return
			}
			if _, err := inspectGTSR(data); err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			name, err := saveGTSR(root, data)
			if err != nil {
				diag.add("ERROR", "GTSR_SAVE", "GTSR", err.Error(), "Проверить права записи в data/raw/gtsr", gtsrDirectory(root))
				http.Error(w, err.Error(), 500)
				return
			}
			write(w, M{"name": name})
		case "api/recordings":
			write(w, recordings(root))
		case "api/attempt-bundle":
			name := r.URL.Query().Get("name")
			v := link.view()
			if v["recording"] == true && filepath.Base(str(v["recordName"])) == name {
				http.Error(w, "Сначала остановите запись", 409)
				return
			}
			data, err := attemptBundle(root, name)
			if err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			w.Header().Set("Content-Type", "application/zip")
			w.Header().Set("Content-Disposition", "attachment; filename=\"mytoyota-attempt.zip\"")
			w.Write(data)
		case "api/replay":
			v, err := replay(root, r.URL.Query().Get("name"))
			if err != nil {
				http.Error(w, err.Error(), 400)
				return
			}
			write(w, v)
		case "api/link":
			write(w, link.view())
		case "api/obd-identity":
			identity := loadPublicOBDIdentity(root)
			if identity["available"] == true {
				identity["storageStatus"] = "saved_locally"
			}
			write(w, identity)
		case "api/scan":
			if r.Method != "POST" {
				http.Error(w, "method", 405)
				return
			}
			write(w, s.scan(gtsDir()))
		case "api/import":
			if r.Method != "POST" {
				http.Error(w, "method", 405)
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, 128<<20)
			if e := r.ParseMultipartForm(4 << 20); e != nil {
				http.Error(w, e.Error(), 400)
				return
			}
			defer r.MultipartForm.RemoveAll()
			f, _, e := r.FormFile("file")
			if e != nil {
				http.Error(w, e.Error(), 400)
				return
			}
			defer f.Close()
			b, e := io.ReadAll(io.LimitReader(f, 128<<20))
			if e != nil {
				http.Error(w, e.Error(), 400)
				return
			}
			dir := filepath.Join(root, "data", "raw", "gtse")
			os.MkdirAll(dir, 0700)
			p := filepath.Join(dir, "import-"+digest(b)+".gtse")
			if e = os.WriteFile(p, b, 0600); e != nil {
				http.Error(w, e.Error(), 500)
				return
			}
			k, e := s.ingest(p)
			if e != nil {
				os.Remove(p)
				diag.add("ERROR", "IMPORT_FAILED", "GTSE", e.Error(), "Проверить, что файл является сохранённым GTSE.", p)
				http.Error(w, e.Error(), 400)
				return
			}
			diag.add("INFO", "IMPORT_OK", "GTSE", fmt.Sprintf("Импортировано записей: %d", k), "", p)
			write(w, M{"newRecords": k})
		case "api/action":
			if r.Method != "POST" {
				http.Error(w, "method", 405)
				return
			}
			var b struct {
				Action          string
				Auto            bool
				Enable          bool
				RecordOnConnect bool
				ECUId           int
				Consent         bool
			}
			r.Body = http.MaxBytesReader(w, r.Body, 4096)
			if json.NewDecoder(r.Body).Decode(&b) != nil {
				http.Error(w, "bad body", 400)
				return
			}
			var e error
			switch b.Action {
			case "probe", "obd", "obd_health", "toyota", "toyota_scan":
				mode := b.Action
				if mode == "toyota_scan" {
					mode = "toyota-scan"
				}
				if mode == "obd_health" {
					mode = "obd-health"
				}
				e = link.startWithRecording(mode, b.Auto, b.RecordOnConnect)
			case "obd_identify":
				if !b.Consent {
					e = errors.New("explicit consent is required before reading Mode 09 vehicle identity")
				} else {
					e = link.startWithRecording("obd-identify", false, false)
				}
			case "ecu_check":
				e = link.startWithRecording(fmt.Sprintf("ecu-check:%d", b.ECUId), false, true)
			case "ecu_identity":
				e = link.startWithRecording(fmt.Sprintf("ecu:%d", b.ECUId), false, true)
			case "stop":
				link.stop()
			case "record":
				e = link.toggleRecord(b.Enable)
			case "exit":
				link.finishRecording("Приложение закрыто пользователем")
				link.stop()
				go func() { time.Sleep(5 * time.Second); os.Exit(0) }()
			default:
				e = errors.New("unsupported action")
			}
			if e != nil {
				diag.add("ERROR", "ACTION_FAILED", "Connection", e.Error(), "Проверить раздел Журнал и состояние адаптера.", b.Action)
				http.Error(w, e.Error(), 400)
				return
			}
			write(w, M{"ok": true})
		default:
			http.NotFound(w, r)
		}
	})
	fmt.Println(url)
	if !*noBrowser {
		go openBrowser(url)
	}
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second}
	log.Fatal(srv.Serve(ln))
}
