# Epoch

Snapshot registry for [Cocoon](https://github.com/projecteru2/cocoon) MicroVMs, backed by S3-compatible object storage.

## Features

- **Content-addressable blobs** — SHA-256 dedup, shared across snapshots
- **Manifest versioning** — name:tag model like Docker images
- **Catalog** — global index of all repositories and tags
- **Cocoon native** — reads/writes Cocoon's `snapshots.json` and data directories
- **S3-compatible** — works with AWS S3, GCS (HMAC), MinIO, etc.
- **Multipart upload** — automatic chunked upload for large files
- **Web UI** — built-in dashboard for browsing repositories and tags
- **OCI Distribution V2 API** — `/v2/` endpoint for pull/push

## Install

```bash
go install github.com/zUZWqEHF/epoch@latest
# or
make build
```

## Usage

### CLI

```bash
epoch push my-snapshot --tag v2
epoch pull my-snapshot:v2
epoch ls
epoch ls my-snapshot
epoch inspect my-snapshot:v2
epoch tag my-snapshot:v2 my-snapshot:latest
epoch rm my-snapshot:v2
```

### HTTP Server

```bash
# Start MySQL
cd deploy && docker compose up -d

# Start the server
epoch serve --addr 0.0.0.0:80
```

## S3 Credentials

Read in order:
1. Environment: `S3_ACCESS_KEY`, `S3_SECRET_KEY`, `S3_BUCKET`, `S3_ENDPOINT`, `S3_REGION`
2. File: `~/.ofs/s3.env`
3. K8s ConfigMap: `kubectl get configmap agent-env -n prod`

## Object Layout

```
epoch/
├── catalog.json
├── manifests/{name}/{tag}.json
└── blobs/sha256/{digest}
```

## Architecture

```
epoch CLI / Web UI / V2 API
        ↓
   registry.Registry
   ├── Push: snapshot dir → hash files → upload blobs → create manifest
   └── Pull: download manifest → download blobs → write snapshot dir + DB
        ↓
   s3.Client (minio-go, S3-compatible)
        ↓
   Object Storage (S3 / GCS / MinIO)
```

## License

MIT
