# The checks from .github/workflows/ci.yml. Run from the repository root.
set -euo pipefail

mkdir -p pkg/ui/web/dist
[ -e pkg/ui/web/dist/index.html ] || echo '<!doctype html>' > pkg/ui/web/dist/index.html

unformatted=$(gofmt -l cmd pkg)
if [ -n "$unformatted" ]; then
  echo "Files needing gofmt: $unformatted"
  exit 1
fi
go mod verify
go vet ./...
staticcheck '-checks=all,-U1000,-ST*' ./...
go test -race ./...
for target in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64; do
  CGO_ENABLED=0 GOOS=${target%/*} GOARCH=${target#*/} go build ./...
done
