package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"debug/pe"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

const toyoCatalogRelativePath = "data/research/toyo-cli/catalog.sqlite"
const toyoCLISourceCommit = "6df0e24d5e696a33d5dd3acd27234ec26e12cb56"
const toyoCatalogRelease = "2026.03.002.02"
const toyoCLIBinaryName = "toyo_cli_windows_amd64.bin"
const toyoCLIBinarySHA256 = "be669be9d6fc17ec0cd82b2006f64d3f40cde611d9e98b932617ce4a1ebacb66"
const toyoCatalogSHA256 = "ff09ef63a171bf7c8386435bf9f83c4a7b84af28aa605733423244060eee1091"

var toyoCLIExtract struct {
	sync.Once
	path string
	err  error
}

type toyoCatalogRequest struct {
	Mode   string `json:"mode"`
	Query  string `json:"query"`
	ECU    string `json:"ecu"`
	Region string `json:"region"`
}

type limitedBuffer struct {
	bytes.Buffer
	limit int
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	if len(p) > b.limit-b.Len() {
		return 0, fmt.Errorf("output exceeds %d bytes", b.limit)
	}
	return b.Buffer.Write(p)
}

func toyoCatalogInfo(root string) M {
	dbPath := filepath.Join(root, filepath.FromSlash(toyoCatalogRelativePath))
	info := M{
		"source":         "https://github.com/kaikozlov/toyota-diagnostics",
		"commit":         toyoCLISourceCommit,
		"release":        toyoCatalogRelease,
		"regions":        []string{"NA", "EU", "JP"},
		"vehicleFit":     "unknown",
		"licenseStatus":  "no license file detected in the reviewed upstream commit",
		"databaseSHA256": toyoCatalogSHA256,
		"helperSHA256":   toyoCLIBinarySHA256,
		"liveOperations": false,
		"databasePath":   dbPath,
	}
	if st, err := os.Stat(dbPath); err == nil && !st.IsDir() {
		info["available"] = true
		info["size"] = st.Size()
	} else {
		info["available"] = false
	}
	return info
}

func buildToyoCatalogArgs(request toyoCatalogRequest, dbPath string) ([]string, error) {
	region := strings.ToUpper(strings.TrimSpace(request.Region))
	if region == "" {
		region = "NA"
	}
	switch region {
	case "NA", "EU", "JP":
	default:
		return nil, fmt.Errorf("каталог toyo-cli содержит только регионы NA, EU и JP")
	}
	query := strings.TrimSpace(request.Query)
	if len(query) > 200 || strings.IndexFunc(query, func(r rune) bool { return r < 0x20 || r == 0x7f }) >= 0 {
		return nil, fmt.Errorf("поисковый запрос слишком длинный или содержит управляющие символы")
	}
	args := []string{"--db", dbPath, "--region", region, "--limit", "100", "--json"}
	switch request.Mode {
	case "status":
		args = append(args, "db", "status")
	case "search":
		if query == "" {
			return nil, fmt.Errorf("введите поисковый запрос")
		}
		args = append(args, "search", query)
	case "ecus":
		args = append(args, "ecu", "list")
		if query != "" {
			args = append(args, query)
		}
	case "vehicles":
		if query == "" {
			return nil, fmt.Errorf("введите модель или номер типа")
		}
		args = append(args, "vehicle", query)
	case "ecu-data", "ecu-dtcs":
		ecu := strings.TrimSpace(request.ECU)
		if ecu == "" || len(ecu) > 120 || strings.IndexFunc(ecu, func(r rune) bool { return r < 0x20 || r == 0x7f }) >= 0 {
			return nil, fmt.Errorf("укажите ECU из каталога")
		}
		kind := "data"
		if request.Mode == "ecu-dtcs" {
			kind = "dtcs"
		}
		args = append(args, "ecu", ecu, kind)
		if query != "" {
			args = append(args, query)
		}
	case "inspect":
		id, err := strconv.ParseInt(query, 10, 64)
		if err != nil || id < 1 {
			return nil, fmt.Errorf("укажите положительный номер записи из результата поиска")
		}
		args = append(args, "inspect", strconv.FormatInt(id, 10))
	default:
		return nil, fmt.Errorf("команда не входит в офлайн-справочник")
	}
	return args, nil
}

func extractToyoCLI() (string, error) {
	toyoCLIExtract.Do(func() {
		data, err := assets.ReadFile(toyoCLIBinaryName)
		if err != nil {
			toyoCLIExtract.err = err
			return
		}
		file, err := pe.NewFile(bytes.NewReader(data))
		if err != nil {
			toyoCLIExtract.err = fmt.Errorf("встроенный toyo-cli повреждён: %w", err)
			return
		}
		machine := file.Machine
		_ = file.Close()
		if machine != pe.IMAGE_FILE_MACHINE_AMD64 {
			toyoCLIExtract.err = fmt.Errorf("встроенный toyo-cli имеет неподдерживаемую PE-архитектуру")
			return
		}
		hash := sha256.Sum256(data)
		if hex.EncodeToString(hash[:]) != toyoCLIBinarySHA256 {
			toyoCLIExtract.err = fmt.Errorf("встроенный toyo-cli не совпадает с проверенной контрольной суммой")
			return
		}
		name := "mytoyota-toyo-cli-" + hex.EncodeToString(hash[:8]) + ".exe"
		path := filepath.Join(os.TempDir(), name)
		if existing, err := os.ReadFile(path); err == nil {
			if sha256.Sum256(existing) == hash {
				toyoCLIExtract.path = path
				return
			}
		}
		if err := os.WriteFile(path, data, 0700); err != nil {
			toyoCLIExtract.err = err
			return
		}
		toyoCLIExtract.path = path
	})
	return toyoCLIExtract.path, toyoCLIExtract.err
}

func runToyoCatalog(root string, request toyoCatalogRequest) (M, error) {
	info := toyoCatalogInfo(root)
	if info["available"] != true {
		return nil, fmt.Errorf("локальная база toyo-cli не найдена: %s", info["databasePath"])
	}
	dbPath := str(info["databasePath"])
	args, err := buildToyoCatalogArgs(request, dbPath)
	if err != nil {
		return nil, err
	}
	path, err := extractToyoCLI()
	if err != nil {
		return nil, fmt.Errorf("не удалось подготовить офлайн-каталог: %w", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Dir = root
	configureChild(cmd)
	stdout, stderr := &limitedBuffer{limit: 8 << 20}, &limitedBuffer{limit: 32 << 10}
	cmd.Stdout, cmd.Stderr = stdout, stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return nil, fmt.Errorf("запрос к локальному каталогу превысил 30 секунд")
		}
		message := strings.TrimSpace(stderr.String())
		if message == "" {
			message = err.Error()
		}
		return nil, fmt.Errorf("toyo-cli: %s", message)
	}
	var result any
	decoder := json.NewDecoder(bytes.NewReader(stdout.Bytes()))
	decoder.UseNumber()
	if err := decoder.Decode(&result); err != nil {
		return nil, fmt.Errorf("toyo-cli вернул некорректный JSON: %w", err)
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		return nil, fmt.Errorf("toyo-cli вернул лишние данные после JSON")
	}
	region := strings.ToUpper(strings.TrimSpace(request.Region))
	if region == "" {
		region = "NA"
	}
	return M{
		"source":  info["source"],
		"commit":  info["commit"],
		"release": info["release"],
		"region":  region,
		"mode":    request.Mode,
		"data":    result,
	}, nil
}
