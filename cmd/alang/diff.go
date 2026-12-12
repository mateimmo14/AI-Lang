package main

import (
	"fmt"
	"strings"
)

type diffOpKind int

const (
	opEqual diffOpKind = iota
	opDelete
	opInsert
)

type diffOp struct {
	kind diffOpKind
	line string
}

func splitDiffLines(s string) []string {
	if s == "" {
		return nil
	}
	s = strings.TrimSuffix(s, "\n")
	return strings.Split(s, "\n")
}

// unifiedDiff produces a readable unified diff between oldText and newText.
func unifiedDiff(oldLabel, newLabel, oldText, newText string) string {
	a := splitDiffLines(oldText)
	b := splitDiffLines(newText)
	ops := lcsDiff(a, b)

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("--- %s\n", oldLabel))
	sb.WriteString(fmt.Sprintf("+++ %s\n", newLabel))

	const ctx = 3
	// Group changed indices into hunks with ctx lines of surrounding context.
	type span struct{ start, end int }
	var hunks []span
	for i, op := range ops {
		if op.kind == opEqual {
			continue
		}
		s := i - ctx
		if s < 0 {
			s = 0
		}
		e := i + ctx + 1
		if e > len(ops) {
			e = len(ops)
		}
		if len(hunks) > 0 && s <= hunks[len(hunks)-1].end {
			hunks[len(hunks)-1].end = e
		} else {
			hunks = append(hunks, span{start: s, end: e})
		}
	}

	// Precompute 1-based line numbers at each op index.
	oldLineAt := make([]int, len(ops)+1)
	newLineAt := make([]int, len(ops)+1)
	ol, nl := 1, 1
	for i, op := range ops {
		oldLineAt[i] = ol
		newLineAt[i] = nl
		switch op.kind {
		case opEqual:
			ol++
			nl++
		case opDelete:
			ol++
		case opInsert:
			nl++
		}
	}
	oldLineAt[len(ops)] = ol
	newLineAt[len(ops)] = nl

	for _, h := range hunks {
		oldCount, newCount := 0, 0
		for i := h.start; i < h.end; i++ {
			switch ops[i].kind {
			case opEqual:
				oldCount++
				newCount++
			case opDelete:
				oldCount++
			case opInsert:
				newCount++
			}
		}
		oldStart := oldLineAt[h.start]
		newStart := newLineAt[h.start]
		if oldCount == 0 {
			oldStart--
		}
		if newCount == 0 {
			newStart--
		}
		sb.WriteString(fmt.Sprintf("@@ -%d,%d +%d,%d @@\n", oldStart, oldCount, newStart, newCount))
		for i := h.start; i < h.end; i++ {
			switch ops[i].kind {
			case opEqual:
				sb.WriteString(" " + ops[i].line + "\n")
			case opDelete:
				sb.WriteString("-" + ops[i].line + "\n")
			case opInsert:
				sb.WriteString("+" + ops[i].line + "\n")
			}
		}
	}
	return sb.String()
}

func lcsDiff(a, b []string) []diffOp {
	n, m := len(a), len(b)
	dp := make([][]int, n+1)
	for i := range dp {
		dp[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if a[i] == b[j] {
				dp[i][j] = dp[i+1][j+1] + 1
			} else if dp[i+1][j] >= dp[i][j+1] {
				dp[i][j] = dp[i+1][j]
			} else {
				dp[i][j] = dp[i][j+1]
			}
		}
	}

	var ops []diffOp
	i, j := 0, 0
	for i < n && j < m {
		if a[i] == b[j] {
			ops = append(ops, diffOp{kind: opEqual, line: a[i]})
			i++
			j++
		} else if dp[i+1][j] >= dp[i][j+1] {
			ops = append(ops, diffOp{kind: opDelete, line: a[i]})
			i++
		} else {
			ops = append(ops, diffOp{kind: opInsert, line: b[j]})
			j++
		}
	}
	for i < n {
		ops = append(ops, diffOp{kind: opDelete, line: a[i]})
		i++
	}
	for j < m {
		ops = append(ops, diffOp{kind: opInsert, line: b[j]})
		j++
	}
	return ops
}
