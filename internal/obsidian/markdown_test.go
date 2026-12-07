package obsidian

import (
	"strings"
	"testing"

	"github.com/Gentleman-Programming/engram/v3/internal/store"
)

func strPtr(s string) *string { return &s }

func TestObservationToMarkdown(t *testing.T) {
	t.Run("all fields populated — frontmatter, body, and wikilinks", func(t *testing.T) {
		topicKey := "auth/jwt"
		sessionID := "abc123"
		project := "eng"
		obs := store.Observation{
			ID:            1,
			Type:          "bugfix",
			Title:         "Fixed the bug",
			Content:       "The fix was simple.",
			Project:       &project,
			Scope:         "project",
			TopicKey:      &topicKey,
			SessionID:     sessionID,
			RevisionCount: 2,
			CreatedAt:     "2026-01-01T10:00:00Z",
			UpdatedAt:     "2026-01-02T10:00:00Z",
		}

		got := ObservationToMarkdown(obs)

		// Frontmatter block must open and close with ---
		if !strings.HasPrefix(got, "---\n") {
			t.Errorf("expected markdown to start with YAML frontmatter delimiter, got: %q", got[:min(len(got), 20)])
		}

		// All required frontmatter keys must be present
		for _, key := range []string{"id:", "type:", "project:", "scope:", "topic_key:", "session_id:", "created_at:", "updated_at:", "revision_count:"} {
			if !strings.Contains(got, key) {
				t.Errorf("frontmatter missing key %q", key)
			}
		}

		// Specific frontmatter values
		if !strings.Contains(got, "type: bugfix") {
			t.Errorf("frontmatter must contain 'type: bugfix'")
		}
		if !strings.Contains(got, "topic_key: auth/jwt") {
			t.Errorf("frontmatter must contain 'topic_key: auth/jwt'")
		}
		if !strings.Contains(got, "session_id: abc123") {
			t.Errorf("frontmatter must contain 'session_id: abc123'")
		}
		if !strings.Contains(got, "revision_count: 2") {
			t.Errorf("frontmatter must contain 'revision_count: 2'")
		}

		// Title as H1 heading
		if !strings.Contains(got, "# Fixed the bug") {
			t.Errorf("expected H1 heading with title, not found in output")
		}

		// Content body
		if !strings.Contains(got, "The fix was simple.") {
			t.Errorf("expected content body in output")
		}

		// Session wikilink
		if !strings.Contains(got, "[[engram/_sessions/abc123|session-abc123]]") {
			t.Errorf("expected session wikilink to engram/_sessions/abc123, not found")
		}

		// Topic wikilink — prefix = "auth" (first segment of "auth/jwt")
		if !strings.Contains(got, "[[engram/_topics/auth|topic-auth]]") {
			t.Errorf("expected topic wikilink to engram/_topics/auth, not found")
		}
	})

	t.Run("no topic_key — topic_key empty in frontmatter, no topic wikilink", func(t *testing.T) {
		project := "eng"
		obs := store.Observation{
			ID:        2,
			Type:      "decision",
			Title:     "Chose SQLite",
			Content:   "SQLite is the right choice.",
			Project:   &project,
			Scope:     "project",
			TopicKey:  nil,
			SessionID: "sess-001",
			CreatedAt: "2026-02-01T00:00:00Z",
			UpdatedAt: "2026-02-01T00:00:00Z",
		}

		got := ObservationToMarkdown(obs)

		// topic_key must appear empty in frontmatter
		if !strings.Contains(got, `topic_key: ""`) {
			t.Errorf("expected 'topic_key: \"\"' in frontmatter for nil topic_key, got output:\n%s", got)
		}

		// No topic wikilink should be emitted
		if strings.Contains(got, "*Topic*") || strings.Contains(got, "_topics/") {
			t.Errorf("expected no topic wikilink when topic_key is nil, but found one")
		}

		// Session wikilink must still be present
		if !strings.Contains(got, "[[engram/_sessions/sess-001|session-sess-001]]") {
			t.Errorf("expected session wikilink to engram/_sessions/sess-001")
		}
	})

	t.Run("no session_id — no session wikilink", func(t *testing.T) {
		topicKey := "arch/db"
		project := "core"
		obs := store.Observation{
			ID:        3,
			Type:      "architecture",
			Title:     "DB Schema decision",
			Content:   "We chose normalized schema.",
			Project:   &project,
			Scope:     "project",
			TopicKey:  &topicKey,
			SessionID: "",
			CreatedAt: "2026-03-01T00:00:00Z",
			UpdatedAt: "2026-03-01T00:00:00Z",
		}

		got := ObservationToMarkdown(obs)

		// No session wikilink when session_id is empty
		if strings.Contains(got, "*Session*") || strings.Contains(got, "_sessions/") {
			t.Errorf("expected no empty session wikilink, but found [[session-]]")
		}

		// Topic wikilink must still be present — prefix = "arch"
		if !strings.Contains(got, "[[engram/_topics/arch|topic-arch]]") {
			t.Errorf("expected topic wikilink to engram/_topics/arch")
		}
	})

	t.Run("multi-segment topic_key — prefix uses last slash part", func(t *testing.T) {
		topicKey := "architecture/obsidian-plugin/explore"
		project := "engram"
		obs := store.Observation{
			ID:        4,
			Type:      "architecture",
			Title:     "Architecture Exploration",
			Content:   "Content here.",
			Project:   &project,
			Scope:     "project",
			TopicKey:  &topicKey,
			SessionID: "s-99",
			CreatedAt: "2026-04-01T00:00:00Z",
			UpdatedAt: "2026-04-01T00:00:00Z",
		}

		got := ObservationToMarkdown(obs)

		// Design says: wikilink prefix = topic_key split on LAST "/"
		// "architecture/obsidian-plugin/explore" → last segment = "explore"
		// But design also says prefix for _topics/ uses -- instead of /
		// The topic link uses the prefix split on the last "/".
		// Re-reading: "[[topic-{prefix}]] where prefix = topic_key split on last '/'"
		// For "architecture/obsidian-plugin/explore" → split on last "/" → prefix = "architecture/obsidian-plugin"
		// In the wikilink, "/" → "--" → [[topic-architecture--obsidian-plugin]]
		if !strings.Contains(got, "[[engram/_topics/architecture--obsidian-plugin|topic-architecture--obsidian-plugin]]") {
			t.Errorf("expected topic wikilink [[topic-architecture--obsidian-plugin]] for topic_key=%q, got:\n%s", topicKey, got)
		}
	})
}

func TestBuildWikilinksTargetHubFiles(t *testing.T) {
	resumeID := "69c979d8-7897-451b-aedf-be475319b9b1:resume:3"
	cases := []struct {
		name      string
		sessionID string
		topicKey  string
		want      []string
	}{
		{
			name:      "common session id",
			sessionID: "5dda2941-b58e-46e2-98b1-5fa33050769a",
			want:      []string{"*Session*: [[engram/_sessions/5dda2941-b58e-46e2-98b1-5fa33050769a|session-5dda2941-b58e-46e2-98b1-5fa33050769a]]"},
		},
		{
			name:      "resume id links the digest hub",
			sessionID: resumeID,
			want:      []string{"*Session*: [[engram/_sessions/~engram-session-f1a29780ab555d7f1b531e32d8461eb07e2160e4eb10d29c1878168164d04d21|session-" + resumeID + "]]"},
		},
		{
			name:      "nested session id stays nested",
			sessionID: "sdd/change-2026-09-10/summary",
			want:      []string{"*Session*: [[engram/_sessions/sdd/change-2026-09-10/summary|session-sdd/change-2026-09-10/summary]]"},
		},
		{
			name:     "topic prefix uses the hub file name",
			topicKey: "architecture/obsidian-plugin/explore",
			want:     []string{"*Topic*: [[engram/_topics/architecture--obsidian-plugin|topic-architecture--obsidian-plugin]]"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := buildWikilinks(tc.sessionID, tc.topicKey)
			if strings.Join(got, "|") != strings.Join(tc.want, "|") {
				t.Fatalf("buildWikilinks(%q, %q) = %q, want %q", tc.sessionID, tc.topicKey, got, tc.want)
			}
		})
	}

	// The link target must name the file the exporter writes.
	for _, id := range []string{"abc123", resumeID, "sdd/x/y"} {
		target := strings.TrimPrefix(sessionHubLinkTarget(id), "engram/_sessions/")
		if target+".md" != sessionHubFileName(id) {
			t.Errorf("session %q: link target %q does not match hub file %q", id, target, sessionHubFileName(id))
		}
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
