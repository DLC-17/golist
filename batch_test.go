package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBatchLifecycle(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "golist_test_*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	bm, err := NewBatchManager(tempDir)
	if err != nil {
		t.Fatalf("failed to create BatchManager: %v", err)
	}

	// 1. Create a batch in dump/
	batchName := "item_shoes_01"
	batchDumpDir := filepath.Join(bm.DumpDir(), batchName)
	if err := os.MkdirAll(batchDumpDir, 0755); err != nil {
		t.Fatal(err)
	}
	testImg := filepath.Join(batchDumpDir, "photo1.jpg")
	if err := os.WriteFile(testImg, []byte("fake image data"), 0644); err != nil {
		t.Fatal(err)
	}

	// Check dump lists it
	dumps, err := bm.ListDumpBatches()
	if err != nil || len(dumps) != 1 || dumps[0] != batchName {
		t.Fatalf("expected dump batch %s, got %v (err: %v)", batchName, dumps, err)
	}

	// 2. Start processing
	procDir, err := bm.StartBatch(batchName)
	if err != nil {
		t.Fatalf("failed to start batch: %v", err)
	}
	if procDir != filepath.Join(bm.ProcessingDir(), batchName) {
		t.Fatalf("unexpected procDir: %s", procDir)
	}

	// Verify dump is now empty, processing has it
	dumps, _ = bm.ListDumpBatches()
	if len(dumps) != 0 {
		t.Fatalf("dump should be empty, got %v", dumps)
	}
	recoverBatches, _ := bm.RecoverProcessing()
	if len(recoverBatches) != 1 || recoverBatches[0] != batchName {
		t.Fatalf("processing should have batch %s, got %v", batchName, recoverBatches)
	}

	// 3. Complete draft
	draft := &ItemDraft{
		ID:             batchName,
		Title:          "Test Shoes",
		CategoryID:     "15709",
		Condition:      "USED_EXCELLENT",
		SuggestedPrice: 49.99,
		ItemSpecifics:  map[string]string{"Brand": "Nike"},
		Description:    "Great shoes",
		Images:         []string{"photo1.jpg"},
	}
	if err := bm.CompleteDraft(batchName, draft); err != nil {
		t.Fatalf("failed to complete draft: %v", err)
	}

	// Verify it is in drafts/
	drafts, err := bm.ListDrafts()
	if err != nil || len(drafts) != 1 || drafts[0] != batchName {
		t.Fatalf("expected drafts to have %s, got %v", batchName, drafts)
	}

	loaded, err := bm.LoadDraft(batchName)
	if err != nil {
		t.Fatalf("failed to load draft: %v", err)
	}
	if loaded.Title != "Test Shoes" || loaded.Status != "DRAFT_PENDING_REVIEW" {
		t.Fatalf("draft content mismatch: %+v", loaded)
	}

	// 4. Mark published
	if err := bm.MarkPublished(batchName, "EBAY-123456"); err != nil {
		t.Fatalf("failed to mark published: %v", err)
	}

	// Verify it is in published/
	status, err := bm.GetStatus()
	if err != nil {
		t.Fatalf("failed to get status: %v", err)
	}
	if status.DraftsCount != 0 || status.PublishedCount != 1 {
		t.Fatalf("expected 0 drafts and 1 published, got %+v", status)
	}
}

func TestCustomDumpDir(t *testing.T) {
	tempBase, err := os.MkdirTemp("", "golist_base_*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tempBase)

	tempDump, err := os.MkdirTemp("", "golist_custom_dump_*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tempDump)

	bm, err := NewBatchManager(tempBase, tempDump)
	if err != nil {
		t.Fatalf("failed to create BatchManager with custom dump: %v", err)
	}

	if bm.DumpDir() != tempDump {
		t.Fatalf("expected DumpDir to be %s, got %s", tempDump, bm.DumpDir())
	}

	batchName := "custom_batch"
	batchPath := filepath.Join(tempDump, batchName)
	if err := os.MkdirAll(batchPath, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(batchPath, "item.jpg"), []byte("data"), 0644); err != nil {
		t.Fatal(err)
	}

	dumps, err := bm.ListDumpBatches()
	if err != nil || len(dumps) != 1 || dumps[0] != batchName {
		t.Fatalf("failed to list custom dump batches: %v", dumps)
	}

	procDir, err := bm.StartBatch(batchName)
	if err != nil {
		t.Fatalf("failed to start batch from custom dump: %v", err)
	}
	if _, err := os.Stat(filepath.Join(procDir, "item.jpg")); err != nil {
		t.Fatalf("file not found in procDir: %v", err)
	}
}

func TestEnsureDirectoriesOnStart(t *testing.T) {
	tempRoot, err := os.MkdirTemp("", "golist_ensure_test_*")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tempRoot)

	baseDir := filepath.Join(tempRoot, "nested", "data")
	dumpDir := filepath.Join(tempRoot, "nested", "Pictures", "GoList Dump")

	// Neither baseDir nor dumpDir exist yet
	bm, err := NewBatchManager(baseDir, dumpDir)
	if err != nil {
		t.Fatalf("NewBatchManager failed: %v", err)
	}

	dirsToCheck := []string{
		baseDir,
		dumpDir,
		bm.ProcessingDir(),
		bm.DraftsDir(),
		bm.PublishedDir(),
	}

	for _, d := range dirsToCheck {
		info, err := os.Stat(d)
		if err != nil {
			t.Fatalf("directory was not generated on start: %s (%v)", d, err)
		}
		if !info.IsDir() {
			t.Fatalf("expected %s to be a directory", d)
		}
	}
}
