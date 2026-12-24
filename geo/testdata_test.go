package geo

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

// 測量成果の切り出しを誤って追跡しないように、N03・G04-c の形式のファイルには合成の印を求める。
func TestSurveyFixturesAreSynthetic(t *testing.T) {
	err := filepath.WalkDir("..", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		// 文書とコードは形式の名前を説明や検査に使う。
		if ext := filepath.Ext(path); ext == ".md" || ext == ".go" {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if (bytes.Contains(data, []byte("N03_007")) || bytes.Contains(data, []byte("ElevationAndSlopeAngle"))) && !bytes.Contains(data[:min(len(data), 1000)], []byte("synthetic")) {
			t.Errorf("%s: missing synthetic marker", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
