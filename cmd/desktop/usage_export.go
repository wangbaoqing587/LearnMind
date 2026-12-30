package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// WebKit in Wails does not consistently support blob downloads. Only the
// native dialog can select a destination. The renderer supplies no file path.
type UsageExport struct {
	ctx    context.Context
	choose func(context.Context, runtime.SaveDialogOptions) (string, error)
}

func (u *UsageExport) startup(ctx context.Context) { u.ctx = ctx }

var trendRow = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2},[0-9]{4}-[0-9]{2}-[0-9]{2},[0-9]+(,[0-9]{4}-[0-9]{2}-[0-9]{2},[0-9]{4}-[0-9]{2}-[0-9]{2},[0-9]+)?$`)

func (u *UsageExport) SaveTrend(csv string) (bool, error) {
	const header = "\uFEFF开始日期(UTC),结束日期(UTC),Token 用量"
	const previous = ",上一周期开始日期(UTC),上一周期结束日期(UTC),上一周期 Token 用量"
	invalid := errors.New("趋势数据格式无效")
	if len(csv) > 16384 {
		return false, invalid
	}
	lines := strings.Split(strings.TrimSuffix(csv, "\r\n"), "\r\n")
	if len(lines) < 2 || len(lines) > 91 || (lines[0] != header && lines[0] != header+previous) {
		return false, invalid
	}
	for _, row := range lines[1:] {
		if !trendRow.MatchString(row) || strings.Count(row, ",") != strings.Count(lines[0], ",") {
			return false, invalid
		}
	}
	path, err := u.choose(u.ctx, runtime.SaveDialogOptions{
		Title: "导出 Token 用量趋势", DefaultFilename: "LearnMind-Token.csv",
		Filters:              []runtime.FileFilter{{DisplayName: "CSV 文件", Pattern: "*.csv"}},
		CanCreateDirectories: true,
	})
	if err != nil || path == "" {
		return false, err
	}
	if !strings.EqualFold(filepath.Ext(path), ".csv") {
		return false, errors.New("请选择 CSV 文件")
	}
	if err = os.WriteFile(path, []byte(csv), 0600); err != nil {
		return false, err
	}
	return true, nil
}
