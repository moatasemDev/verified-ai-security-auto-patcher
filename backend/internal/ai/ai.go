package ai

import (
	"context"

	"task/internal/detector"
	"task/internal/patcher"
)

// Provider هو عقد أي مزود ذكاء: خذ الكود وقائمة الثغرات، وأعد قائمة هَنكات.
type Provider interface {
	GeneratePatch(ctx context.Context, code string, findings []detector.Finding) ([]patcher.Hunk, error)
}

// StubProvider مزود وهمي للاختبار فقط: لا يتصل بأي شبكة،
// ويعيد الإصلاح المعروف لحقن SQL عند سطر الثغرة.
type StubProvider struct{}

func (StubProvider) GeneratePatch(ctx context.Context, code string, findings []detector.Finding) ([]patcher.Hunk, error) {
	for _, f := range findings {
		if f.ID == "SQLInjection" {
			return []patcher.Hunk{{
				ID:          "SQLInjection-1",
				StartLine:   f.Line,
				EndLine:     f.Line,
				Replacement: "\tdb.QueryRow(\"SELECT name FROM users WHERE id = ?\", id)",
			}}, nil
		}
	}
	return nil, nil
}
