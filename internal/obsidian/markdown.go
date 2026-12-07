package obsidian

import (
	"fmt"
	"strings"

	"github.com/Gentleman-Programming/engram/v3/internal/store"
)

// ObservationToMarkdown converts a store.Observation into an Obsidian-compatible
// markdown string with YAML frontmatter, an H1 title, the content body,
// and a wikilinks footer section.
func ObservationToMarkdown(obs store.Observation) string {
	return observationToMarkdown(obs, true)
}

// observationToMarkdown renders obs. linkTopic controls the topic footer link:
// the exporter passes false when no topic hub will exist for the prefix, so the
// note never carries a wikilink to a missing file.
func observationToMarkdown(obs store.Observation, linkTopic bool) string {
	var sb strings.Builder

	topicKey := ""
	if obs.TopicKey != nil {
		topicKey = *obs.TopicKey
	}
	project := ""
	if obs.Project != nil {
		project = *obs.Project
	}

	// ── YAML Frontmatter ──────────────────────────────────────────────────────
	sb.WriteString("---\n")
	fmt.Fprintf(&sb, "id: %d\n", obs.ID)
	fmt.Fprintf(&sb, "type: %s\n", obs.Type)
	fmt.Fprintf(&sb, "project: %s\n", project)
	fmt.Fprintf(&sb, "scope: %s\n", obs.Scope)
	if topicKey == "" {
		sb.WriteString("topic_key: \"\"\n")
	} else {
		fmt.Fprintf(&sb, "topic_key: %s\n", topicKey)
	}
	fmt.Fprintf(&sb, "session_id: %s\n", obs.SessionID)
	fmt.Fprintf(&sb, "created_at: %q\n", obs.CreatedAt)
	fmt.Fprintf(&sb, "updated_at: %q\n", obs.UpdatedAt)
	fmt.Fprintf(&sb, "revision_count: %d\n", obs.RevisionCount)
	fmt.Fprintf(&sb, "tags:\n  - %s\n", project)
	if obs.Type != "" {
		fmt.Fprintf(&sb, "  - %s\n", obs.Type)
	}
	fmt.Fprintf(&sb, "aliases:\n  - %q\n", obs.Title)
	sb.WriteString("---\n")

	// ── Title as H1 ───────────────────────────────────────────────────────────
	sb.WriteString("\n")
	fmt.Fprintf(&sb, "# %s\n", obs.Title)
	sb.WriteString("\n")

	// ── Content Body ──────────────────────────────────────────────────────────
	sb.WriteString(obs.Content)
	sb.WriteString("\n")

	// ── Wikilinks Footer ──────────────────────────────────────────────────────
	linkedTopicKey := topicKey
	if !linkTopic {
		linkedTopicKey = ""
	}
	wikilinks := buildWikilinks(obs.SessionID, linkedTopicKey)
	if len(wikilinks) > 0 {
		sb.WriteString("\n---\n")
		for _, link := range wikilinks {
			sb.WriteString(link)
			sb.WriteString("\n")
		}
	}

	return sb.String()
}

// hubLinkRoot is the vault-relative folder that holds every exported note.
// Hub links use the full vault path so an unrelated note with the same
// basename elsewhere in the vault can never capture them.
const hubLinkRoot = "engram"

// buildWikilinks returns the wikilink lines for a given session ID and topic key.
// Each link targets the hub file the exporter actually writes, with the legacy
// readable name as alias:
//
//	*Session*: [[engram/_sessions/{sessionHubFileName without .md}|session-{id}]]
//	*Topic*: [[engram/_topics/{topicHubBaseName}|topic-{prefix with "/" → "--"}]]
//
// The session link is omitted when session_id is empty, the topic link when
// topic_key is empty.
func buildWikilinks(sessionID, topicKey string) []string {
	var links []string

	if sessionID != "" {
		links = append(links, fmt.Sprintf("*Session*: [[%s|%s]]",
			sessionHubLinkTarget(sessionID), "session-"+sessionID))
	}

	if topicKey != "" {
		base := topicHubBaseName(topicPrefix(topicKey))
		links = append(links, fmt.Sprintf("*Topic*: [[%s|%s]]",
			topicHubLinkTarget(base), "topic-"+base))
	}

	return links
}

// sessionHubLinkTarget is the vault path, without extension, of the hub that
// the exporter writes for sessionID (see sessionHubFileName).
func sessionHubLinkTarget(sessionID string) string {
	base := strings.TrimSuffix(sessionHubFileName(sessionID), ".md")
	base = strings.ReplaceAll(base, "\\", "/")
	return hubLinkRoot + "/_sessions/" + base
}

// topicHubBaseName is the file name, without extension, of the topic hub for
// a topic prefix: "/" becomes "--" so the hub stays a single file.
func topicHubBaseName(prefix string) string {
	return strings.ReplaceAll(prefix, "/", "--")
}

// topicHubLinkTarget is the vault path, without extension, of a topic hub.
func topicHubLinkTarget(base string) string {
	return hubLinkRoot + "/_topics/" + base
}

// topicPrefix extracts the prefix from a topic_key.
// For "auth/jwt" → "auth"
// For "architecture/obsidian-plugin/explore" → "architecture/obsidian-plugin"
// For "standalone" → "standalone"
func topicPrefix(topicKey string) string {
	idx := strings.LastIndex(topicKey, "/")
	if idx < 0 {
		return topicKey
	}
	return topicKey[:idx]
}
