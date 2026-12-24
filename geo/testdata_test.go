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
	err := filepath.WalkDir("testdata", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) == ".md" {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if (bytes.Contains(data, []byte("N03_007")) || bytes.Contains(data, []byte("ElevationAndSlopeAngle"))) && !bytes.Contains(data, []byte("synthetic")) {
			t.Errorf("%s: missing synthetic marker", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
