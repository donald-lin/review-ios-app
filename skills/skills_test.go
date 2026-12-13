package skills

import (
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/tel0955850213/review-ios-app/internal/rules"
)

func TestEmbeddedSkillFrontmatter(t *testing.T) {
	s := string(ReviewIOSApp)
	if !strings.HasPrefix(s, "---\nname: review-ios-app\n") {
		t.Fatalf("frontmatter must start with name: review-ios-app, got %q", s[:min(len(s), 60)])
	}
	m := regexp.MustCompile(`(?m)^description: (.+)$`).FindStringSubmatch(s)
	if m == nil {
		t.Fatal("description missing")
	}
	if n := utf8.RuneCountInString(m[1]); n == 0 || n > 1024 {
		t.Fatalf("description length %d, want 1..1024", n)
	}
}

func TestSkillMentionsOnlyExistingRules(t *testing.T) {
	for _, id := range regexp.MustCompile(`RIA\d{3}`).FindAllString(string(ReviewIOSApp), -1) {
		if _, ok := rules.ByID(id); !ok {
			t.Errorf("SKILL.md mentions %s, which is not a rule", id)
		}
	}
}
