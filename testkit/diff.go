package testkit

import "strings"

// diffMaxCells caps the size of the table Diff builds for the part of the
// inputs that differs. Past it, Diff shows that whole part as removed and then
// added instead of finding the smallest diff. 4M cells is about 16 MB.
var diffMaxCells = 4 << 20

// Diff returns a line diff from want to got. Lines only in want are prefixed
// with "- ", lines only in got with "+ ", shared lines with two spaces.
// It returns "" when the inputs are equal.
//
// Lines shared at the start and end are matched first. When the part left in
// between is very large, it is shown as all removed and then all added, so
// memory stays bounded even for big expected-output files.
func Diff(want, got string) string {
	if want == got {
		return ""
	}
	a := strings.Split(want, "\n")
	b := strings.Split(got, "\n")

	// Lines shared at the start and the end.
	pre := 0
	for pre < len(a) && pre < len(b) && a[pre] == b[pre] {
		pre++
	}
	suf := 0
	for suf < len(a)-pre && suf < len(b)-pre && a[len(a)-1-suf] == b[len(b)-1-suf] {
		suf++
	}

	var sb strings.Builder
	for _, line := range a[:pre] {
		sb.WriteString("  " + line + "\n")
	}

	midA, midB := a[pre:len(a)-suf], b[pre:len(b)-suf]
	if int64(len(midA)+1)*int64(len(midB)+1) <= int64(diffMaxCells) {
		diffLCS(&sb, midA, midB)
	} else {
		for _, line := range midA {
			sb.WriteString("- " + line + "\n")
		}
		for _, line := range midB {
			sb.WriteString("+ " + line + "\n")
		}
	}

	for _, line := range a[len(a)-suf:] {
		sb.WriteString("  " + line + "\n")
	}
	return sb.String()
}

// diffLCS writes a smallest line diff of a and b, using a longest common
// subsequence table stored in one slice.
func diffLCS(sb *strings.Builder, a, b []string) {
	n, m := len(a), len(b)
	w := m + 1
	lcs := make([]int32, (n+1)*w)
	at := func(i, j int) int32 { return lcs[i*w+j] }

	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			switch {
			case a[i] == b[j]:
				lcs[i*w+j] = at(i+1, j+1) + 1
			case at(i+1, j) >= at(i, j+1):
				lcs[i*w+j] = at(i+1, j)
			default:
				lcs[i*w+j] = at(i, j+1)
			}
		}
	}

	i, j := 0, 0
	for i < n || j < m {
		switch {
		case i < n && j < m && a[i] == b[j]:
			sb.WriteString("  " + a[i] + "\n")
			i++
			j++
		case j < m && (i == n || at(i, j+1) > at(i+1, j)):
			sb.WriteString("+ " + b[j] + "\n")
			j++
		default:
			sb.WriteString("- " + a[i] + "\n")
			i++
		}
	}
}
