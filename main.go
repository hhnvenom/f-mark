package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/filesystem"

	"fmark/fg"
	"fmark/store"
)

//go:embed all:web/dist
var webDist embed.FS

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

// infoResponse is what /api/info returns; a second launch uses it to find a
// running instance.
type infoResponse struct {
	App     string `json:"app"`
	Version string `json:"version"`
	DataDir string `json:"dataDir"` // the app's copies of uploaded files, with history
}

// desktopCSP keeps the page from connecting anywhere but this app.
const desktopCSP = "default-src 'self'; connect-src 'self'; img-src 'self' data: blob:; style-src 'self' 'unsafe-inline'; " +
	"script-src 'self'; object-src 'none'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

type backupDoc struct {
	App      string             `json:"app"`
	Format   int                `json:"format"`
	Created  int64              `json:"created"`
	Settings *Settings          `json:"settings,omitempty"`
	Files    []store.BackupFile `json:"files"`
}

// runningInstance reports whether fmark already serves dataDir at addr.
func runningInstance(addr, dataDir string) bool {
	client := http.Client{Timeout: time.Second}
	res, err := client.Get("http://" + addr + "/api/info")
	if err != nil {
		return false
	}
	defer res.Body.Close()
	var info infoResponse
	return json.NewDecoder(res.Body).Decode(&info) == nil && info.App == "fmark" && info.DataDir == dataDir
}

// localOnly rejects requests that could come from another web site the user
// has open: a Host other than this machine (DNS rebinding), and cross-site
// writes, which cannot add the custom header without a CORS preflight that
// this server never grants.
func localOnly(c *fiber.Ctx) error {
	host := string(c.Request().Host())
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	host = strings.Trim(host, "[]")
	if host != "127.0.0.1" && host != "localhost" && host != "::1" {
		return fiber.NewError(fiber.StatusForbidden, "chỉ truy cập từ máy này")
	}
	if c.Method() != fiber.MethodGet && c.Method() != fiber.MethodHead && c.Get("X-Fmark") != "1" {
		return fiber.NewError(fiber.StatusForbidden, "yêu cầu không hợp lệ")
	}
	return c.Next()
}

// httpError maps store errors to HTTP status codes.
func httpError(err error) error {
	var invalid store.InvalidFileError
	switch {
	case err == nil:
		return nil
	case errors.Is(err, store.ErrInvalidName):
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	case errors.Is(err, store.ErrNotFound):
		return fiber.NewError(fiber.StatusNotFound, err.Error())
	case errors.Is(err, store.ErrExists):
		return fiber.NewError(fiber.StatusConflict, err.Error())
	case errors.As(err, &invalid):
		return fiber.NewError(fiber.StatusUnprocessableEntity, err.Error())
	}
	return err
}

func param(c *fiber.Ctx, key string) string {
	v, err := url.PathUnescape(c.Params(key))
	if err != nil {
		return ""
	}
	return v
}

func sendFile(c *fiber.Ctx, name string, content []byte) error {
	ascii := strings.Map(func(r rune) rune {
		if r < 0x20 || r > 0x7e || r == '"' || r == '\\' {
			return '_'
		}
		return r
	}, name)
	c.Set(fiber.HeaderContentType, "application/octet-stream")
	c.Set(fiber.HeaderContentDisposition,
		`attachment; filename="`+ascii+`"; filename*=UTF-8''`+url.PathEscape(name))
	return c.Send(content)
}

// uploadName turns the uploaded file name into a .fg name inside the store.
func uploadName(original string) string {
	name := filepath.Base(strings.ReplaceAll(original, `\`, "/"))
	if ext := filepath.Ext(name); strings.EqualFold(ext, ".xml") || strings.EqualFold(ext, ".fg") {
		name = strings.TrimSuffix(name, ext)
	}
	return strings.TrimSpace(name) + ".fg"
}

func main() {
	dir := flag.String("dir", "", "thư mục dữ liệu của app (mặc định: fmark-data cạnh file chạy; bản .app trên macOS: ~/Documents/fmark)")
	addr := flag.String("addr", "127.0.0.1:3210", "địa chỉ lắng nghe")
	noBrowser := flag.Bool("no-browser", false, "không tự mở trình duyệt")
	flag.Parse()

	dataDir := *dir
	if dataDir == "" {
		var legacy string
		var err error
		if dataDir, legacy, err = defaultDataDir(); err != nil {
			log.Fatal(err)
		}
		if legacy != "" {
			if moved, err := store.Migrate(legacy, dataDir); err != nil {
				log.Fatalf("không chuyển được dữ liệu cũ sang %s: %v", dataDir, err)
			} else if len(moved) > 0 {
				log.Printf("đã chuyển %d tệp và lịch sử phiên bản sang %s", len(moved), dataDir)
			}
		}
	}
	dataDir, _ = filepath.Abs(dataDir)
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		log.Fatal(err)
	}
	st, err := store.Open(dataDir)
	if err != nil {
		log.Fatal(err)
	}

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		if runningInstance(*addr, dataDir) {
			// Launched again while running: just bring the page back up.
			log.Printf("fmark đang chạy sẵn tại http://%s", *addr)
			if !*noBrowser {
				openURL("http://" + *addr)
			}
			return
		}
		// Port taken by something else: let the OS pick a free one.
		host, _, _ := net.SplitHostPort(*addr)
		if host == "" {
			host = "127.0.0.1"
		}
		if ln, err = net.Listen("tcp", net.JoinHostPort(host, "0")); err != nil {
			log.Fatal(err)
		}
	}
	pageURL := "http://" + ln.Addr().String()

	app := fiber.New(fiber.Config{
		DisableStartupMessage: true,
		BodyLimit:             64 << 20,
	})
	// The page may only talk to this app on this machine: no request can
	// carry data anywhere else, even if a script tried to.
	app.Use(func(c *fiber.Ctx) error {
		c.Set("Content-Security-Policy", desktopCSP)
		c.Set("X-Content-Type-Options", "nosniff")
		c.Set("Referrer-Policy", "no-referrer")
		return c.Next()
	})
	api := app.Group("/api", localOnly)

	api.Get("/info", func(c *fiber.Ctx) error {
		return c.JSON(infoResponse{App: "fmark", Version: version, DataDir: dataDir})
	})

	api.Post("/reveal", func(c *fiber.Ctx) error {
		if err := openURL(dataDir); err != nil {
			return err
		}
		return c.JSON(fiber.Map{"ok": true})
	})

	settings := &settingsFile{path: filepath.Join(dataDir, ".fmark", "settings.json")}

	api.Get("/settings", func(c *fiber.Ctx) error {
		return c.JSON(settings.Load())
	})

	api.Put("/settings", func(c *fiber.Ctx) error {
		var v Settings
		if err := c.BodyParser(&v); err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "dữ liệu gửi lên không hợp lệ")
		}
		v.TeacherName = strings.TrimSpace(v.TeacherName)
		v.FormURL = strings.TrimSpace(v.FormURL)
		v.NameEntry = strings.TrimPrefix(strings.TrimSpace(v.NameEntry), "entry.")
		if err := settings.Save(v); err != nil {
			return err
		}
		return c.JSON(v)
	})

	// handoff saves the working copy into Downloads and shows it selected in
	// Finder / Explorer, ready to drop into a form's upload box.
	api.Post("/files/:name/handoff", func(c *fiber.Ctx) error {
		name := param(c, "name")
		raw, err := st.Read(name)
		if err != nil {
			return httpError(err)
		}
		dir, err := downloadsDir()
		if err != nil {
			return err
		}
		path, err := saveCopy(dir, name, raw)
		if err != nil {
			return err
		}
		revealFile(path)
		return c.JSON(fiber.Map{"path": path, "size": len(raw)})
	})

	api.Post("/shutdown", func(c *fiber.Ctx) error {
		go func() {
			time.Sleep(200 * time.Millisecond)
			app.ShutdownWithTimeout(3 * time.Second)
		}()
		return c.JSON(fiber.Map{"ok": true})
	})

	api.Get("/files", func(c *fiber.Ctx) error {
		files, err := st.List()
		if err != nil {
			return err
		}
		return c.JSON(files)
	})

	api.Post("/files", func(c *fiber.Ctx) error {
		fh, err := c.FormFile("file")
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "thiếu tệp tải lên")
		}
		name := uploadName(fh.Filename)
		if n := c.FormValue("name"); n != "" {
			name = n
		}
		r, err := fh.Open()
		if err != nil {
			return err
		}
		defer r.Close()
		raw, err := io.ReadAll(r)
		if err != nil {
			return err
		}
		v, err := st.Upload(name, raw, c.FormValue("replace") == "1")
		if err != nil {
			return httpError(err)
		}
		return c.JSON(fiber.Map{"name": name, "version": v})
	})

	api.Get("/files/:name", func(c *fiber.Ctx) error {
		name := param(c, "name")
		raw, err := st.Read(name)
		if err != nil {
			return httpError(err)
		}
		f, err := fg.Decode(raw)
		if err != nil {
			return fiber.NewError(fiber.StatusUnprocessableEntity, err.Error())
		}
		return c.JSON(fiber.Map{
			"name": name,
			// false when the file holds something this tool does not model;
			// saving would then drop or reformat that content.
			"lossless": bytes.Equal(f.Encode(), bytes.TrimSpace(raw)),
			"data":     f,
		})
	})

	api.Put("/files/:name", func(c *fiber.Ctx) error {
		var f fg.File
		if err := c.BodyParser(&f); err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "dữ liệu gửi lên không hợp lệ")
		}
		f.Normalize()
		if err := f.Validate(); err != nil {
			return fiber.NewError(fiber.StatusBadRequest, err.Error())
		}
		save := st.Save
		if c.Query("auto") == "1" {
			save = st.Autosave
		}
		v, err := save(param(c, "name"), &f)
		if err != nil {
			return httpError(err)
		}
		return c.JSON(fiber.Map{"version": v})
	})

	api.Patch("/files/:name", func(c *fiber.Ctx) error {
		var body struct {
			Name string `json:"name"`
		}
		if err := c.BodyParser(&body); err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "dữ liệu gửi lên không hợp lệ")
		}
		to := strings.TrimSpace(body.Name)
		if err := st.Rename(param(c, "name"), to); err != nil {
			return httpError(err)
		}
		return c.JSON(fiber.Map{"name": to})
	})

	api.Delete("/files/:name", func(c *fiber.Ctx) error {
		moved, err := st.Delete(param(c, "name"))
		if err != nil {
			return httpError(err)
		}
		return c.JSON(fiber.Map{"trash": moved})
	})

	api.Get("/files/:name/download", func(c *fiber.Ctx) error {
		name := param(c, "name")
		raw, err := st.Read(name)
		if err != nil {
			return httpError(err)
		}
		return sendFile(c, name, raw)
	})

	api.Get("/files/:name/versions", func(c *fiber.Ctx) error {
		vs, err := st.Versions(param(c, "name"))
		if err != nil {
			return httpError(err)
		}
		return c.JSON(vs)
	})

	api.Post("/files/:name/versions", func(c *fiber.Ctx) error {
		v, err := st.Checkpoint(param(c, "name"))
		if err != nil {
			return httpError(err)
		}
		return c.JSON(fiber.Map{"version": v})
	})

	api.Get("/files/:name/versions/:id/download", func(c *fiber.Ctx) error {
		name, id := param(c, "name"), param(c, "id")
		raw, err := st.VersionContent(name, id)
		if err != nil {
			return httpError(err)
		}
		stamp := id
		if t, err := time.Parse("20060102T150405.000000000", id); err == nil {
			stamp = t.Local().Format("2006-01-02_150405")
		}
		return sendFile(c, strings.TrimSuffix(name, filepath.Ext(name))+"@"+stamp+".fg", raw)
	})

	api.Post("/files/:name/versions/:id/restore", func(c *fiber.Ctx) error {
		v, err := st.Restore(param(c, "name"), param(c, "id"))
		if err != nil {
			return httpError(err)
		}
		return c.JSON(fiber.Map{"version": v})
	})

	// Backup: every file with its history (and the form settings) in one JSON document.
	api.Get("/backup", func(c *fiber.Ctx) error {
		files, err := st.Export()
		if err != nil {
			return err
		}
		s := settings.Load()
		return c.JSON(backupDoc{App: "fmark", Format: 1, Created: time.Now().UnixMilli(), Settings: &s, Files: files})
	})

	api.Post("/backup", func(c *fiber.Ctx) error {
		var doc backupDoc
		if err := json.Unmarshal(c.Body(), &doc); err != nil || doc.App != "fmark" || doc.Files == nil {
			return fiber.NewError(fiber.StatusUnprocessableEntity, "không phải tệp sao lưu của f-mark")
		}
		res := st.Import(doc.Files)
		// Bring the form link along only when this copy has none yet.
		if cur := settings.Load(); cur.FormURL == "" && doc.Settings != nil && doc.Settings.FormURL != "" {
			settings.Save(*doc.Settings)
		}
		return c.JSON(res)
	})

	api.Use(func(c *fiber.Ctx) error { return fiber.ErrNotFound })

	dist, err := fs.Sub(webDist, "web/dist")
	if err != nil {
		log.Fatal(err)
	}
	app.Use("/", filesystem.New(filesystem.Config{Root: http.FS(dist)}))

	fmt.Printf("fmark %s đang chạy tại %s\nThư mục dữ liệu: %s\nĐóng cửa sổ này (hoặc bấm \"Thoát\" trong ứng dụng) để tắt.\n", version, pageURL, dataDir)
	if !*noBrowser {
		go openURL(pageURL)
	}
	if err := app.Listener(ln); err != nil {
		log.Fatal(err)
	}
}
