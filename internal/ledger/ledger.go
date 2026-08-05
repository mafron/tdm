// Package ledger は spec_dir 配下の YAML 台帳の読み込みを担う。
package ledger

// Implements: SPEC-018, SPEC-033, SPEC-054, DES-024

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/mafron/tdm/internal/model"
	"gopkg.in/yaml.v3"
)

// Load は specDir 配下の YAML 台帳を読み込む。designs.yaml と
// review-items.yaml はオプショナル。
func Load(specDir string) (*model.Ledger, error) {
	var reqFile struct {
		Requirements []model.Requirement `yaml:"requirements"`
	}
	if err := loadYAML(filepath.Join(specDir, "requirements.yaml"), &reqFile); err != nil {
		return nil, err
	}
	var specFile struct {
		Specs []model.Spec `yaml:"specs"`
	}
	if err := loadYAML(filepath.Join(specDir, "specs.yaml"), &specFile); err != nil {
		return nil, err
	}

	l := &model.Ledger{
		Requirements: reqFile.Requirements,
		Specs:        specFile.Specs,
	}

	designPath := filepath.Join(specDir, "designs.yaml")
	if _, err := os.Stat(designPath); err == nil {
		var designFile struct {
			Designs []model.Design `yaml:"designs"`
		}
		if err := loadYAML(designPath, &designFile); err != nil {
			return nil, err
		}
		l.Designs = designFile.Designs
	}

	reviewPath := filepath.Join(specDir, "review-items.yaml")
	if _, err := os.Stat(reviewPath); err == nil {
		var reviewFile struct {
			ReviewItems []model.ReviewItem `yaml:"review_items"`
		}
		if err := loadYAML(reviewPath, &reviewFile); err != nil {
			return nil, err
		}
		l.ReviewItems = reviewFile.ReviewItems
	}

	if err := validateEnums(l); err != nil {
		return nil, err
	}
	return l, nil
}

func validateEnums(l *model.Ledger) error {
	validReqStatus := map[string]bool{"planned": true, "active": true, "deferred": true, "dropped": true}
	validVerify := map[string]bool{"test": true, "manual": true}
	validSpecStatus := map[string]bool{"planned": true, "implemented": true}
	for _, r := range l.Requirements {
		if !validReqStatus[r.Status] {
			return fmt.Errorf("requirement %s: invalid status %q (want planned|active|deferred|dropped)", r.ID, r.Status)
		}
	}
	for _, s := range l.Specs {
		if !validVerify[s.Verify] {
			return fmt.Errorf("spec %s: invalid verify %q (want test|manual)", s.ID, s.Verify)
		}
		if !validSpecStatus[s.Status] {
			return fmt.Errorf("spec %s: invalid status %q (want planned|implemented)", s.ID, s.Status)
		}
	}
	for _, d := range l.Designs {
		if !validVerify[d.Verify] {
			return fmt.Errorf("design %s: invalid verify %q (want test|manual)", d.ID, d.Verify)
		}
		if !validSpecStatus[d.Status] {
			return fmt.Errorf("design %s: invalid status %q (want planned|implemented)", d.ID, d.Status)
		}
	}
	return nil
}

// loadYAML は台帳を厳格に復号する (ADR-0019)。モデルが表現できないキーは
// 黙って捨てず読み込みエラーにする — description が15件書かれたまま
// 一度も表示されなかったのは、未知キーが無言で捨てられていたため。
func loadYAML(path string, out any) error {
	data, err := os.ReadFile(path) // #nosec G304
	if err != nil {
		return fmt.Errorf("load %s: %w", path, err)
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(out); err != nil {
		if errors.Is(err, io.EOF) {
			return nil // 空ファイルは空の台帳として扱う
		}
		return fmt.Errorf("parse %s: %w", path, err)
	}
	return nil
}
