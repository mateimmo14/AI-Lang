package compiler

import (
	"strings"

	"github.com/mateimmo14/AI-Lang/internal/checker"
)

// EstimateTokens approximates LLM token count (~4 characters per token).
func EstimateTokens(text string) int {
	if text == "" {
		return 0
	}
	return (len(text) + 3) / 4
}

// FormatStat holds size and estimated token metrics for a single output format.
type FormatStat struct {
	Format Format
	Bytes  int
	Lines  int
	Tokens int
}

// ProgramStats summarizes structural and token metrics across all output formats.
type ProgramStats struct {
	SourceFile    string
	Mode          string
	Steps         int
	EmbeddedFiles int
	EmbeddedBytes int
	Formats       []FormatStat
}

// CollectStats compiles prog across markdown, xml, and compact formats and computes metrics.
func CollectStats(prog *checker.ResolvedProgram) ProgramStats {
	embedCount, embedBytes := countEmbeds(prog)
	formats := []Format{FormatMarkdown, FormatXML, FormatCompact}
	stats := ProgramStats{
		SourceFile:    prog.SourceFile,
		Mode:          prog.Mode,
		EmbeddedFiles: embedCount,
		EmbeddedBytes: embedBytes,
		Formats:       make([]FormatStat, 0, len(formats)),
	}
	for _, f := range formats {
		out, steps := CompileWithFormat(prog, f)
		if stats.Steps == 0 {
			stats.Steps = steps
		}
		lines := 0
		if out != "" {
			lines = strings.Count(out, "\n")
			if !strings.HasSuffix(out, "\n") {
				lines++
			}
		}
		stats.Formats = append(stats.Formats, FormatStat{
			Format: f,
			Bytes:  len(out),
			Lines:  lines,
			Tokens: EstimateTokens(out),
		})
	}
	return stats
}

func countEmbeds(prog *checker.ResolvedProgram) (int, int) {
	count, bytes := 0, 0
	for _, em := range prog.Embeds {
		count++
		bytes += len(em.Content)
	}
	c2, b2 := countEmbedsInItems(prog.Items)
	return count + c2, bytes + b2
}

func countEmbedsInItems(items []checker.PlanItem) (int, int) {
	count, bytes := 0, 0
	for _, item := range items {
		switch it := item.(type) {
		case *checker.EmbedStep:
			count++
			bytes += len(it.Content)
		case *checker.SectionItem:
			c, b := countEmbedsInItems(it.Items)
			count += c
			bytes += b
		case *checker.IfStep:
			c1, b1 := countEmbedsInItems(it.Then)
			c2, b2 := countEmbedsInItems(it.Else)
			count += c1 + c2
			bytes += b1 + b2
		case *checker.ForStep:
			c, b := countEmbedsInItems(it.Body)
			count += c
			bytes += b
		case *checker.AddedFileItem:
			for _, em := range it.Embeds {
				count++
				bytes += len(em.Content)
			}
			c, b := countEmbedsInItems(it.Items)
			count += c
			bytes += b
		}
	}
	return count, bytes
}
