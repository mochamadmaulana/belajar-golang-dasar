# Belajar Golang Dasar
Dikarenakan PC saya jadul/kentang maka saya memutuskan untuk belajar golang dasar ini menggunakan ***Linux Ubuntu***, ***docker*** untuk containering, ***air*** untuk re-compile file ***go*** secara otomatis tanpa harus menjalankan ***go run*** pada terminal.

## Tools & Package
- OS Linux Ubuntu
- Go 1.26
- Docker CLI
- github.com/air-verse/air@latest

## Materi yang dipelajari :
- Setup project
- type data number
- type data boolean
- type data string
- variable

## Struktur Folder
```text
belajar-golang-dasar/
├── docker-compose.yaml
├── Dockerfile
├── go.mod
└── README.md
```
  
## Setup Project
1. Buat file ***docker-compose.yaml***: 
2. Buat file ***Dockerfile***
3. Buat file ***.air.toml*** untuk konfigurasi air
4. Buat file ***go.mod***

Pastikan file-file yang akan dibuat berada pada folder ***belajar-golang-dasar***

Buat file seperti berikut: `go.mod`
  ```bash
  module belajar-golang-dasar

  go 1.26
  ```

Buat seperti berikut: `docker-compose.yaml`
  ```bash
  services:
    belajar-golang-dasar:
      build: .
      image: belajar-golang-dasar:latest
      container_name: belajar-golang-dasar
      restart: always
      ports:
        - "9000:8080"
      networks:
        - shared-network
      volumes:
        - .:/app
        - /app/tmp

  networks:
    shared-network:
      external: true
  ```

Buat seperti berikut: `Dockerfile`
  ```bash
  FROM golang:1.26-alpine

  WORKDIR /app

  RUN apk add --no-cache git

  RUN go install github.com/air-verse/air@latest

  COPY go.mod go.sum* ./
  RUN go mod download

  COPY . .

  EXPOSE 8080

  CMD ["air", "-c", ".air.toml"]
  ```

Buat seperti berikut: `.air.toml`
  ```bash
  root = "."
  tmp_dir = "tmp"

  [build]
    # Perintah untuk compile aplikasi Go
    cmd = "go build -buildvcs=false -o ./tmp/main ."
    # File binary hasil compile yang akan dijalankan
    bin = "./tmp/main"
    # Ekstensi file yang akan dipantau
    include_ext = ["go", "tpl", "tmpl", "toml", "html", "env"]
    # Folder yang diabaikan agar tidak memberatkan file watcher
    exclude_dir = ["assets", "tmp", "vendor", ".git"]
    # Delay sebelum re-compile (milidetik)
    delay = 1000
  ```

## Instalasi
Setelah membuat file-file yang dibutuhkan untuk setup project, maka langkah selanjutnya melakukan instalasi.
- Jalankan perintah berikut:
  ```bash
  docker compose up -d --build
  ```

- Periksa apakah container berjalan atau tidak, jalankan perintah berikut:
  ```bash
  docker ps -a
  ```