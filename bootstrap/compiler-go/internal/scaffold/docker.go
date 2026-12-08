package scaffold

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// CreateDockerFiles menghasilkan Dockerfile, docker-compose.yml, dan .dockerignore
// pada direktori proyek Garudaku agar siap dijalankan di Docker / Kubernetes.
func CreateDockerFiles(projectDir, appName string) ([]string, error) {
	if projectDir == "" {
		projectDir = "."
	}
	if appName == "" || appName == "." {
		if abs, err := filepath.Abs(projectDir); err == nil {
			appName = filepath.Base(abs)
		} else {
			appName = "garudaku-app"
		}
	}
	serviceName := strings.ToLower(strings.ReplaceAll(appName, " ", "-"))

	// Cek apakah bootstrap/compiler-go tersedia secara lokal di direktori ini
	localCompiler := false
	if _, err := os.Stat(filepath.Join(projectDir, "bootstrap", "compiler-go", "go.mod")); err == nil {
		localCompiler = true
	}

	var dockerfile string
	if localCompiler {
		dockerfile = `# Dockerfile — Bahasa Pemrograman Garudaku & Framework Nusantara
FROM golang:1.25-alpine AS builder
WORKDIR /src
COPY bootstrap/compiler-go ./
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/garudaku ./cmd/garudaku

FROM alpine:3.20
WORKDIR /app
COPY --from=builder /out/garudaku /usr/local/bin/garudaku
COPY . .
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 CMD wget -qO- http://127.0.0.1:8080/up || exit 1
CMD ["sh", "-c", "garudaku migrasi jalankan --pasokan && garudaku run utama.gku"]
`
	} else {
		dockerfile = `# Dockerfile — Proyek Aplikasi Garudaku & Framework Nusantara
FROM golang:1.25-alpine AS builder
RUN apk add --no-cache git
WORKDIR /src
RUN git clone --depth 1 https://github.com/IlhamHattaManggala/Garudaku.git .
WORKDIR /src/bootstrap/compiler-go
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/garudaku ./cmd/garudaku

FROM alpine:3.20
WORKDIR /app
COPY --from=builder /out/garudaku /usr/local/bin/garudaku
COPY --from=builder /src/pustaka ./pustaka
COPY . .
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 CMD wget -qO- http://127.0.0.1:8080/up || exit 1
CMD ["sh", "-c", "garudaku migrasi jalankan --pasokan && garudaku run utama.gku"]
`
	}

	compose := fmt.Sprintf(`services:
  %s:
    build: .
    container_name: %s
    ports:
      - "8080:8080"
    environment:
      - GARUDAKU_UI_MODE=web
      - GARUDAKU_LINGKUNGAN=produksi
    restart: unless-stopped
`, serviceName, serviceName)

	dockerignore := `.git
dist
*.exe
*.apk
*.db
node_modules
`

	files := map[string]string{
		filepath.Join(projectDir, "Dockerfile"):         dockerfile,
		filepath.Join(projectDir, "docker-compose.yml"): compose,
		filepath.Join(projectDir, ".dockerignore"):      dockerignore,
	}

	var created []string
	for p, content := range files {
		if err := os.WriteFile(p, []byte(content), 0644); err != nil {
			return created, fmt.Errorf("gagal menulis '%s': %v", p, err)
		}
		created = append(created, p)
	}
	return created, nil
}

func makeDocker(name string) (string, error) {
	created, err := CreateDockerFiles(".", name)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Berkas kontainer Docker berhasil dibuat:\n  - %s\n\nJalankan dengan:\n  docker compose up --build",
		strings.Join(created, "\n  - ")), nil
}
