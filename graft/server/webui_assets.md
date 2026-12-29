# server/webui_assets.go

- assetEntry · struct · L51-L57 — assetEntry
- loadAsset · function · L62-L90 — func loadAsset(fsys fs.FS, name string) (*assetEntry, error)
- assetContentType · function · L92-L97 — func assetContentType(name string) string
- assetCompressible · function · L99-L110 — func assetCompressible(ctype string) bool
- gzipAccepted · function · L115-L152 — func gzipAccepted(r *http.Request) bool
- serveWebAsset · function · L157-L188 — func serveWebAsset(w http.ResponseWriter, r *http.Request, fsys fs.FS, name string, immutable bool) bool
- webuiImmutable · function · L193-L195 — func webuiImmutable(name string) bool
