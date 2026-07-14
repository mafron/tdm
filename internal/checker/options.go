package checker

// Implements: SPEC-061

import (
	"os"
	"path/filepath"

	"github.com/mafron/tdm/internal/adr"
	"github.com/mafron/tdm/internal/config"
	"github.com/mafron/tdm/internal/model"
	"github.com/mafron/tdm/internal/work"
)

// BuildOptions assembles a fully-populated Options for a repository so every
// surface — CLI (check/json/dashboard), the web server, and snapshot — runs the
// identical rule set. Callers pass the ledger inputs they already scanned; the
// ADR and work-layer inputs that adr-dangling-enforces and planned-without-work
// depend on are loaded here, in one place, so the surfaces cannot silently drift
// into building a partial Options that suppresses those rules.
func BuildOptions(root string, cfg config.Config, strict bool, links []model.TestLink, implLinks []model.ImplLink, sourceFiles []string) Options {
	return Options{
		Strict:      strict,
		Root:        root,
		Links:       links,
		ImplLinks:   implLinks,
		SourceFiles: sourceFiles,
		ADRs:        loadADRs(root, cfg),
		Works:       loadWorks(root, cfg),
		HasWorkDir:  hasWorkDir(root, cfg),
	}
}

// loadADRs は enforces 検証用に ADR を読み込む。ディレクトリ不在などは空扱い。
func loadADRs(root string, cfg config.Config) []adr.ADR {
	adrs, err := adr.LoadDir(filepath.Join(root, cfg.ADRDir))
	if err != nil {
		return nil
	}
	return adrs
}

// loadWorks は strict 免除判定用に v2 work manifest を読み込む。
// 読めない場合は空扱い (免除が効かないだけで、実因は lint-work が報告する)。
func loadWorks(root string, cfg config.Config) []work.Package {
	if cfg.WorkDir == "" {
		return nil
	}
	works, err := work.LoadDir(filepath.Join(root, cfg.WorkDir))
	if err != nil {
		return nil
	}
	return works
}

// hasWorkDir は work dir の存在を返す (planned-without-work の有効化判定)。
func hasWorkDir(root string, cfg config.Config) bool {
	if cfg.WorkDir == "" {
		return false
	}
	info, err := os.Stat(filepath.Join(root, cfg.WorkDir))
	return err == nil && info.IsDir()
}
