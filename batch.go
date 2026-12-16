package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

type ItemDraft struct {
	ID             string            `json:"id"`
	Title          string            `json:"title"`
	CategoryID     string            `json:"category_id"`
	CategoryName   string            `json:"category_name,omitempty"`
	Condition      string            `json:"condition"` // NEW, LIKE_NEW, USED_EXCELLENT, USED_GOOD, FOR_PARTS
	SuggestedPrice float64           `json:"suggested_price"`
	ItemSpecifics  map[string]string `json:"item_specifics"`
	Description    string            `json:"description"`
	Images         []string          `json:"images"`
	Status         string            `json:"status"` // DRAFT_PENDING_REVIEW, APPROVED, PUBLISHED
	EbayListingID  string            `json:"ebay_listing_id,omitempty"`
	CreatedAt      string            `json:"created_at"`
	UpdatedAt      string            `json:"updated_at"`
}

type BatchManager struct {
	baseDir string
	dumpDir string
}

func NewBatchManager(baseDir string, customDumpDir ...string) (*BatchManager, error) {
	bm := &BatchManager{baseDir: baseDir}
	if len(customDumpDir) > 0 && strings.TrimSpace(customDumpDir[0]) != "" {
		bm.dumpDir = strings.TrimSpace(customDumpDir[0])
	}
	if err := bm.EnsureDirectories(); err != nil {
		return nil, err
	}
	return bm, nil
}

// EnsureDirectories verifies and creates all required pipeline directories if not present on the system.
func (bm *BatchManager) EnsureDirectories() error {
	dirs := []string{
		bm.baseDir,
		bm.DumpDir(),
		bm.ProcessingDir(),
		bm.DraftsDir(),
		bm.PublishedDir(),
	}
	for _, d := range dirs {
		if err := os.MkdirAll(d, 0755); err != nil {
			return fmt.Errorf("failed to create directory %s: %w", d, err)
		}
	}

	// If a custom dumpDir is configured, ensure local baseDir/dump also exists or links to it
	localDump := filepath.Join(bm.baseDir, "dump")
	if bm.dumpDir != "" && filepath.Clean(bm.dumpDir) != filepath.Clean(localDump) {
		if _, err := os.Stat(localDump); os.IsNotExist(err) {
			if err := createDirLink(localDump, bm.dumpDir); err != nil {
				_ = os.MkdirAll(localDump, 0755)
			}
		}
	}
	return nil
}

func createDirLink(link, target string) error {
	if runtime.GOOS == "windows" {
		cmd := exec.Command("cmd", "/c", "mklink", "/J", link, target)
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("%w: %s", err, string(out))
		}
		return nil
	}
	return os.Symlink(target, link)
}

func (bm *BatchManager) DumpDir() string {
	if bm.dumpDir != "" {
		return bm.dumpDir
	}
	return filepath.Join(bm.baseDir, "dump")
}
func (bm *BatchManager) ProcessingDir() string { return filepath.Join(bm.baseDir, "processing") }
func (bm *BatchManager) DraftsDir() string     { return filepath.Join(bm.baseDir, "drafts") }
func (bm *BatchManager) PublishedDir() string  { return filepath.Join(bm.baseDir, "published") }

// ListDumpBatches returns pending folders inside dump/
func (bm *BatchManager) ListDumpBatches() ([]string, error) {
	bm.autoBundleLooseImages()
	return listSubdirs(bm.DumpDir())
}

func (bm *BatchManager) autoBundleLooseImages() {
	entries, err := os.ReadDir(bm.DumpDir())
	if err != nil {
		return
	}
	for _, e := range entries {
		if !e.IsDir() {
			ext := strings.ToLower(filepath.Ext(e.Name()))
			if ext == ".jpg" || ext == ".jpeg" || ext == ".png" || ext == ".webp" {
				baseName := strings.TrimSuffix(e.Name(), filepath.Ext(e.Name()))
				targetDir := filepath.Join(bm.DumpDir(), "batch_"+baseName)
				if err := os.MkdirAll(targetDir, 0755); err == nil {
					_ = os.Rename(filepath.Join(bm.DumpDir(), e.Name()), filepath.Join(targetDir, e.Name()))
				}
			}
		}
	}
}

// ListDrafts returns batches currently in drafts/
func (bm *BatchManager) ListDrafts() ([]string, error) {
	return listSubdirs(bm.DraftsDir())
}

// RecoverProcessing returns batches stuck in processing/ from previous interruptions
func (bm *BatchManager) RecoverProcessing() ([]string, error) {
	return listSubdirs(bm.ProcessingDir())
}

// StartBatch moves dump/<batchName> to processing/<batchName> atomically
func (bm *BatchManager) StartBatch(batchName string) (string, error) {
	src := filepath.Join(bm.DumpDir(), batchName)
	dst := filepath.Join(bm.ProcessingDir(), batchName)
	if err := os.Rename(src, dst); err != nil {
		if fallbackErr := moveDirFallback(src, dst); fallbackErr != nil {
			return "", fmt.Errorf("failed to move batch to processing: %w (fallback error: %v)", err, fallbackErr)
		}
	}
	return dst, nil
}

func moveDirFallback(src, dst string) error {
	if err := copyDir(src, dst); err != nil {
		return err
	}
	return os.RemoveAll(src)
}

func (bm *BatchManager) MetadataDir() string {
	d := filepath.Join(bm.baseDir, ".metadata")
	_ = os.MkdirAll(d, 0755)
	return d
}

func (bm *BatchManager) DraftFilePath(batchName string) string {
	metaPath := filepath.Join(bm.MetadataDir(), batchName+".json")
	if _, err := os.Stat(metaPath); err == nil {
		return metaPath
	}
	for _, parent := range []string{bm.DraftsDir(), bm.PublishedDir()} {
		for _, name := range []string{"item.json", ".item.json"} {
			p := filepath.Join(parent, batchName, name)
			if _, err := os.Stat(p); err == nil {
				return p
			}
		}
	}
	return metaPath
}

// CompleteDraft moves processing/<batchName> to drafts/<batchName> and saves listing previews without polluting the batch with item.json
func (bm *BatchManager) CompleteDraft(batchName string, draft *ItemDraft) error {
	src := filepath.Join(bm.ProcessingDir(), batchName)
	dst := filepath.Join(bm.DraftsDir(), batchName)
	if _, err := os.Stat(dst); err == nil {
		dst = filepath.Join(bm.DraftsDir(), fmt.Sprintf("%s_%s", batchName, time.Now().Format("20060102_150405")))
	}

	if err := os.Rename(src, dst); err != nil {
		if fallbackErr := moveDirFallback(src, dst); fallbackErr != nil {
			return fmt.Errorf("failed to move batch to drafts: %w (fallback error: %v)", err, fallbackErr)
		}
	}

	draft.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	if draft.CreatedAt == "" {
		draft.CreatedAt = draft.UpdatedAt
	}
	if draft.Status == "" {
		draft.Status = "DRAFT_PENDING_REVIEW"
	}

	// Save internal structured metadata in .metadata/ rather than placing raw item.json inside the user's batch folder
	metaPath := filepath.Join(bm.MetadataDir(), batchName+".json")
	data, err := json.MarshalIndent(draft, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to encode draft json: %w", err)
	}
	if err := os.WriteFile(metaPath, data, 0644); err != nil {
		return err
	}

	// Generate clean human-readable preview and summary inside the batch
	writeDraftPreviews(dst, draft)
	return nil
}

func writeDraftPreviews(dir string, draft *ItemDraft) {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("TITLE:           %s\n", draft.Title))
	sb.WriteString(fmt.Sprintf("PRICE:           $%.2f\n", draft.SuggestedPrice))
	sb.WriteString(fmt.Sprintf("CATEGORY:        %s (ID: %s)\n", draft.CategoryName, draft.CategoryID))
	sb.WriteString(fmt.Sprintf("CONDITION:       %s\n\n", draft.Condition))
	sb.WriteString("ITEM SPECIFICS:\n")
	for k, v := range draft.ItemSpecifics {
		sb.WriteString(fmt.Sprintf("  • %s: %s\n", k, v))
	}
	sb.WriteString(fmt.Sprintf("\nDESCRIPTION:\n%s\n", draft.Description))
	_ = os.WriteFile(filepath.Join(dir, "summary.txt"), []byte(sb.String()), 0644)

	var imgHtml strings.Builder
	for _, img := range draft.Images {
		imgHtml.WriteString(fmt.Sprintf("<img src='%s' style='max-width:320px; border-radius:8px; border:1px solid #ddd; margin:5px;' />", img))
	}
	var specRows strings.Builder
	for k, v := range draft.ItemSpecifics {
		specRows.WriteString(fmt.Sprintf("<tr><td style='font-weight:600; padding:6px 12px; background:#f8f9fa; border:1px solid #e9ecef;'>%s</td><td style='padding:6px 12px; border:1px solid #e9ecef;'>%s</td></tr>", k, v))
	}
	html := fmt.Sprintf(`<!DOCTYPE html>
<html>
<head>
<meta charset="utf-8">
<title>%s - GoList Preview</title>
<style>
  body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; background: #f0f2f5; padding: 30px; margin: 0; color: #1c1e21; }
  .card { max-width: 800px; margin: 0 auto; background: white; border-radius: 12px; box-shadow: 0 4px 14px rgba(0,0,0,0.08); overflow: hidden; padding: 28px; }
  .badge { display: inline-block; padding: 4px 10px; border-radius: 20px; background: #e3f2fd; color: #1976d2; font-weight: bold; font-size: 13px; margin-bottom: 12px; }
  h1 { font-size: 22px; margin: 0 0 10px; line-height: 1.3; }
  .price { font-size: 28px; font-weight: bold; color: #2e7d32; margin-bottom: 18px; }
  .gallery { display: flex; flex-wrap: wrap; margin-bottom: 24px; gap: 10px; }
  table { width: 100%%; border-collapse: collapse; margin-bottom: 24px; }
  .desc-box { background: #fafafa; border-radius: 8px; border: 1px solid #eee; padding: 18px; white-space: pre-wrap; line-height: 1.5; font-size: 14px; }
</style>
</head>
<body>
<div class="card">
  <div class="badge">GoList Draft • %s</div>
  <h1>%s</h1>
  <div class="price">$%.2f</div>
  <div class="gallery">%s</div>
  <h3>Item Specifics</h3>
  <table>%s</table>
  <h3>Listing Description</h3>
  <div class="desc-box">%s</div>
</div>
</body>
</html>`, draft.Title, draft.Status, draft.Title, draft.SuggestedPrice, imgHtml.String(), specRows.String(), draft.Description)
	_ = os.WriteFile(filepath.Join(dir, "preview.html"), []byte(html), 0644)
}

// LoadDraft loads draft metadata, checking .metadata/ first, with fallback to legacy batch item.json
func (bm *BatchManager) LoadDraft(batchName string) (*ItemDraft, error) {
	metaPath := filepath.Join(bm.MetadataDir(), batchName+".json")
	data, err := os.ReadFile(metaPath)
	if err != nil {
		for _, parent := range []string{bm.DraftsDir(), bm.PublishedDir()} {
			for _, name := range []string{"item.json", ".item.json"} {
				legacyPath := filepath.Join(parent, batchName, name)
				if d, e := os.ReadFile(legacyPath); e == nil {
					data = d
					err = nil
					break
				}
			}
			if err == nil {
				break
			}
		}
	}
	if err != nil {
		return nil, fmt.Errorf("failed to read draft metadata for %s: %w", batchName, err)
	}
	var draft ItemDraft
	if err := json.Unmarshal(data, &draft); err != nil {
		return nil, fmt.Errorf("invalid draft json: %w", err)
	}
	return &draft, nil
}

// SaveDraft updates draft metadata in .metadata/ and refreshes previews
func (bm *BatchManager) SaveDraft(batchName string, draft *ItemDraft) error {
	draft.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	data, err := json.MarshalIndent(draft, "", "  ")
	if err != nil {
		return err
	}
	metaPath := filepath.Join(bm.MetadataDir(), batchName+".json")
	if err := os.WriteFile(metaPath, data, 0644); err != nil {
		return err
	}
	for _, parent := range []string{bm.DraftsDir(), bm.PublishedDir()} {
		batchDir := filepath.Join(parent, batchName)
		if _, err := os.Stat(batchDir); err == nil {
			writeDraftPreviews(batchDir, draft)
		}
	}
	return nil
}

// MarkPublished updates draft status and moves drafts/<batchName> to published/<batchName>
func (bm *BatchManager) MarkPublished(batchName string, ebayListingID string) error {
	draft, err := bm.LoadDraft(batchName)
	if err != nil {
		return err
	}
	draft.Status = "PUBLISHED"
	draft.EbayListingID = ebayListingID
	draft.UpdatedAt = time.Now().UTC().Format(time.RFC3339)

	if err := bm.SaveDraft(batchName, draft); err != nil {
		return err
	}

	src := filepath.Join(bm.DraftsDir(), batchName)
	dst := filepath.Join(bm.PublishedDir(), batchName)
	return os.Rename(src, dst)
}

// CollectImages finds all image files in a given directory
func CollectImages(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var images []string
	exts := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".webp": true}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(e.Name()))
		if exts[ext] {
			images = append(images, filepath.Join(dir, e.Name()))
		}
	}
	return images, nil
}

type StatusSummary struct {
	DumpCount       int
	ProcessingCount int
	DraftsCount     int
	PublishedCount  int
}

func (bm *BatchManager) GetStatus() (StatusSummary, error) {
	var s StatusSummary
	d, err := listSubdirs(bm.DumpDir())
	if err == nil {
		s.DumpCount = len(d)
	}
	p, err := listSubdirs(bm.ProcessingDir())
	if err == nil {
		s.ProcessingCount = len(p)
	}
	dr, err := listSubdirs(bm.DraftsDir())
	if err == nil {
		s.DraftsCount = len(dr)
	}
	pub, err := listSubdirs(bm.PublishedDir())
	if err == nil {
		s.PublishedCount = len(pub)
	}
	return s, nil
}

func listSubdirs(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var subdirs []string
	for _, e := range entries {
		if e.IsDir() {
			subdirs = append(subdirs, e.Name())
		}
	}
	return subdirs, nil
}
