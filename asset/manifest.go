package asset

// FileEntry records one payload file inside a package and its SHA-256 digest.
type FileEntry struct {
	Path   string `json:"path"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

// Manifest is the machine-readable packing list for a built package.
type Manifest struct {
	PackageName string      `json:"packageName"`
	Status      string      `json:"status"` // "pass" or "fail"
	Assets      []*Asset    `json:"assets"`
	Files       []FileEntry `json:"files"`
	Diagnostics []string    `json:"diagnostics"`
}

const (
	// StatusPass means the scan found no errors.
	StatusPass = "pass"
	// StatusFail means the scan found at least one error.
	StatusFail = "fail"
)
