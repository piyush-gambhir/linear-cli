package cmd

import (
	"fmt"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/piyush-gambhir/linear-cli/cli-go/internal/client"
	"github.com/piyush-gambhir/linear-cli/cli-go/internal/output"
)

var commentTable = &output.TableDef{
	Headers: []string{"ID", "AUTHOR", "CREATED", "BODY"},
	RowFunc: func(item any) []string {
		c := item.(client.Comment)
		return []string{c.ID, userName(c.User), shortDate(c.CreatedAt), truncate(c.Body, 80)}
	},
}

const maxUploadBytes = 100 << 20

// uploadFiles uploads local files to Linear's storage and returns their asset
// URLs, in order.
func uploadFiles(paths []string) ([]string, error) {
	var urls []string
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		if len(data) > maxUploadBytes {
			return nil, fmt.Errorf("%s is larger than %d MiB", p, maxUploadBytes>>20)
		}
		ct := mime.TypeByExtension(strings.ToLower(filepath.Ext(p)))
		if ct == "" {
			ct = http.DetectContentType(data)
		}
		if i := strings.Index(ct, ";"); i > 0 && !strings.HasPrefix(ct, "text/") {
			ct = ct[:i]
		}
		info("Uploading %s (%d bytes) ...", filepath.Base(p), len(data))
		u, err := lc.UploadFile(ct, filepath.Base(p), data)
		if err != nil {
			return nil, fmt.Errorf("uploading %s: %w", p, err)
		}
		urls = append(urls, u)
	}
	return urls, nil
}

func markdownLinks(paths, urls []string) string {
	var b strings.Builder
	for i, u := range urls {
		name := filepath.Base(paths[i])
		ct := mime.TypeByExtension(strings.ToLower(filepath.Ext(name)))
		if strings.HasPrefix(ct, "image/") {
			fmt.Fprintf(&b, "\n\n![%s](%s)", name, u)
		} else {
			fmt.Fprintf(&b, "\n\n[%s](%s)", name, u)
		}
	}
	return b.String()
}

func newIssueCommentCmd() *cobra.Command {
	var (
		body, bodyFile, replyTo string
		files                   []string
	)
	c := &cobra.Command{
		Use:   "comment [issue]",
		Short: "Add a comment to an issue (Markdown)",
		Long: `Add a comment. The body is Markdown, from -b, -F <file>, or stdin ("-b -").
--attach uploads files and links them in the comment (images inline).

Examples:
  linear issue comment ENG-123 -b "Fixed in #42"
  linear issue comment -b "Ready for review"          # git branch's issue
  linear issue comment ENG-123 -F notes.md --attach screenshot.png
  linear issue comment ENG-123 -b "Agreed" --reply-to <commentId>`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			text, ok, err := readText(body, bodyFile)
			if err != nil {
				return err
			}
			if !ok && len(files) == 0 {
				if !canPrompt() {
					return fmt.Errorf("a comment body is required: -b, -F, or --attach")
				}
				if text, err = prompt("Comment: "); err != nil {
					return err
				}
			}
			id, err := issueRef(args)
			if err != nil {
				return err
			}
			if len(files) > 0 {
				urls, err := uploadFiles(files)
				if err != nil {
					return err
				}
				text = strings.TrimSpace(text + markdownLinks(files, urls))
			}
			input := map[string]any{"issueId": id, "body": text}
			if replyTo != "" {
				input["parentId"] = replyTo
			}
			cm, err := lc.CreateComment(input)
			if err != nil {
				return err
			}
			info("Commented on %s: %s", id, cm.URL)
			if machineOutput() {
				return render(cm, nil)
			}
			return renderOne(cm, commentTable)
		},
	}
	c.Flags().StringVarP(&body, "body", "b", "", "Comment text in Markdown (\"-\" reads stdin)")
	c.Flags().StringVarP(&bodyFile, "body-file", "F", "", "Read the comment from a file (\"-\" for stdin)")
	c.Flags().StringArrayVar(&files, "attach", nil, "Upload a file and link it in the comment (repeatable)")
	c.Flags().StringVar(&replyTo, "reply-to", "", "Reply in the thread of this comment id")
	return mutating(c)
}

func newIssueCommentsCmd() *cobra.Command {
	var (
		limit int
		all   bool
	)
	c := &cobra.Command{
		Use:   "comments [issue]",
		Short: "List an issue's comments, oldest first",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := issueRef(args)
			if err != nil {
				return err
			}
			cs, err := lc.IssueComments(id, effectiveLimit(limit, all))
			if err != nil {
				return err
			}
			return render(cs, commentTable)
		},
	}
	addListFlags(c, &limit, &all, 50)
	return c
}

func newIssueSubscribeCmd(sub bool) *cobra.Command {
	var user string
	use, short := "subscribe", "Subscribe to an issue's notifications"
	if !sub {
		use, short = "unsubscribe", "Unsubscribe from an issue's notifications"
	}
	c := &cobra.Command{
		Use:   use + " [issue]",
		Short: short,
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := issueRef(args)
			if err != nil {
				return err
			}
			uid := ""
			if user != "" {
				if uid, err = resolveUser(user); err != nil {
					return err
				}
			}
			if err := lc.SubscribeIssue(id, uid, sub); err != nil {
				return err
			}
			info("%sd %s", strings.ToUpper(use[:1])+use[1:], id)
			return printResult(use+"d", map[string]any{"issue": id, "user_id": uid})
		},
	}
	c.Flags().StringVar(&user, "user", "", "Subscribe someone else (email or name) instead of you")
	return mutating(c)
}

func newIssueRelateCmd() *cobra.Command {
	var blocks, blockedBy, related, duplicateOf []string
	c := &cobra.Command{
		Use:   "relate <issue>",
		Short: "Relate an issue to others (blocks, blocked by, related, duplicate of)",
		Example: `  linear issue relate ENG-1 --blocks ENG-2
  linear issue relate ENG-1 --blocked-by ENG-3 --related ENG-4
  linear issue relate ENG-5 --duplicate-of ENG-1`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := issueRef(args)
			if err != nil {
				return err
			}
			type rel struct{ from, to, typ string }
			var rels []rel
			for _, o := range blocks {
				rels = append(rels, rel{id, o, "blocks"})
			}
			for _, o := range blockedBy {
				rels = append(rels, rel{o, id, "blocks"})
			}
			for _, o := range related {
				rels = append(rels, rel{id, o, "related"})
			}
			for _, o := range duplicateOf {
				rels = append(rels, rel{id, o, "duplicate"})
			}
			if len(rels) == 0 {
				return fmt.Errorf("pass --blocks, --blocked-by, --related or --duplicate-of")
			}
			var out []client.Relation
			for _, r := range rels {
				from, err := issueRef([]string{r.from})
				if err != nil {
					return err
				}
				to, err := issueRef([]string{r.to})
				if err != nil {
					return err
				}
				created, err := lc.CreateRelation(from, to, r.typ)
				if err != nil {
					return err
				}
				info("%s %s %s", from, relationLabel(r.typ, false), to)
				out = append(out, *created)
			}
			return render(out, relationTable)
		},
	}
	c.Flags().StringArrayVar(&blocks, "blocks", nil, "Issue that this one blocks (repeatable)")
	c.Flags().StringArrayVar(&blockedBy, "blocked-by", nil, "Issue that blocks this one (repeatable)")
	c.Flags().StringArrayVar(&related, "related", nil, "Related issue (repeatable)")
	c.Flags().StringArrayVar(&duplicateOf, "duplicate-of", nil, "Mark this issue a duplicate of another")
	return mutating(c)
}

type relationRow struct {
	ID       string `json:"id"`
	Relation string `json:"relation"`
	Issue    string `json:"issue"`
	Title    string `json:"title"`
	State    string `json:"state,omitempty"`
}

var relationTable = &output.TableDef{
	Headers: []string{"ID", "TYPE", "ISSUE", "RELATED"},
	RowFunc: func(item any) []string {
		r := item.(client.Relation)
		from, to := "-", "-"
		if r.Issue != nil {
			from = r.Issue.Identifier
		}
		if r.RelatedIssue != nil {
			to = r.RelatedIssue.Identifier
		}
		return []string{r.ID, r.Type, from, to}
	},
}

func newIssueRelationsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "relations [issue]",
		Short: "List an issue's relations in both directions",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := issueRef(args)
			if err != nil {
				return err
			}
			issue, err := lc.Issue(id)
			if err != nil {
				return err
			}
			rows := []relationRow{}
			add := func(r client.Relation, other *client.IssueRef, inverse bool) {
				if other == nil {
					return
				}
				row := relationRow{ID: r.ID, Relation: relationLabel(r.Type, inverse), Issue: other.Identifier, Title: other.Title}
				if other.State != nil {
					row.State = other.State.Name
				}
				rows = append(rows, row)
			}
			for _, r := range issue.Relations {
				add(r, r.RelatedIssue, false)
			}
			for _, r := range issue.InverseRelations {
				add(r, r.Issue, true)
			}
			return render(rows, &output.TableDef{
				Headers: []string{"RELATION", "ISSUE", "STATE", "TITLE", "ID"},
				RowFunc: func(item any) []string {
					r := item.(relationRow)
					return []string{r.Relation, r.Issue, dash(r.State), truncate(r.Title, 60), r.ID}
				},
			})
		},
	}
}

func newIssueUnrelateCmd() *cobra.Command {
	return mutating(&cobra.Command{
		Use:   "unrelate <relation-id>",
		Short: "Remove an issue relation (ids from 'linear issue relations')",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := lc.DeleteRelation(args[0]); err != nil {
				return err
			}
			info("Removed relation %s", args[0])
			return printResult("deleted", map[string]any{"relation_id": args[0]})
		},
	})
}

var attachmentTable = &output.TableDef{
	Headers: []string{"ID", "TITLE", "URL", "CREATED"},
	RowFunc: func(item any) []string {
		a := item.(client.Attachment)
		return []string{a.ID, truncate(a.Title, 40), a.URL, shortDate(a.CreatedAt)}
	},
}

func newIssueAttachCmd() *cobra.Command {
	var title string
	c := &cobra.Command{
		Use:   "attach <issue> <file>...",
		Short: "Upload files and attach them to an issue",
		Long: `Upload files to Linear (private to your workspace) and attach them to an
issue. Each file becomes an attachment titled with its file name (or --title
when attaching one file).

Examples:
  linear issue attach ENG-123 ./screenshot.png
  linear issue attach ENG-123 ./crash.log ./trace.json`,
		Args: cobra.MinimumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := issueRef(args[:1])
			if err != nil {
				return err
			}
			files := args[1:]
			urls, err := uploadFiles(files)
			if err != nil {
				return err
			}
			var out []client.Attachment
			for i, u := range urls {
				t := filepath.Base(files[i])
				if title != "" && len(files) == 1 {
					t = title
				}
				a, err := lc.CreateAttachment(map[string]any{"issueId": id, "url": u, "title": t})
				if err != nil {
					return err
				}
				out = append(out, *a)
			}
			info("Attached %d file(s) to %s", len(out), id)
			return render(out, attachmentTable)
		},
	}
	c.Flags().StringVar(&title, "title", "", "Attachment title (single file only)")
	return mutating(c)
}

func newIssueLinkCmd() *cobra.Command {
	var title string
	c := &cobra.Command{
		Use:   "link <issue> <url>",
		Short: "Attach a URL to an issue (GitHub PRs, Slack, Sentry, docs ... render richly)",
		Args:  cobra.ExactArgs(2),
		Example: `  linear issue link ENG-123 https://github.com/acme/app/pull/42
  linear issue link ENG-123 https://docs.acme.com/spec --title "Spec"`,
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := issueRef(args[:1])
			if err != nil {
				return err
			}
			a, err := lc.LinkURL(id, args[1], title)
			if err != nil {
				return err
			}
			info("Linked %s to %s", args[1], id)
			return renderOne(a, attachmentTable)
		},
	}
	c.Flags().StringVar(&title, "title", "", "Link title")
	return mutating(c)
}

func newIssueAttachmentsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "attachments [issue]",
		Short: "List an issue's attachments and links",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := issueRef(args)
			if err != nil {
				return err
			}
			as, err := lc.IssueAttachments(id)
			if err != nil {
				return err
			}
			return render(as, attachmentTable)
		},
	}
}

func newIssueDetachCmd() *cobra.Command {
	var yes bool
	c := &cobra.Command{
		Use:   "detach <attachment-id>",
		Short: "Delete an attachment (ids from 'linear issue attachments')",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := confirm("Delete attachment "+args[0]+"?", yes); err != nil {
				return err
			}
			if err := lc.DeleteAttachment(args[0]); err != nil {
				return err
			}
			info("Deleted attachment %s", args[0])
			return printResult("deleted", map[string]any{"attachment_id": args[0]})
		},
	}
	c.Flags().BoolVarP(&yes, "yes", "y", false, "Skip the confirmation prompt")
	return mutating(c)
}
