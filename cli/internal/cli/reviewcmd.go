package cli

import (
	"io"
	"os"
	"path/filepath"
	"unicode/utf8"

	"github.com/spf13/cobra"

	"github.com/F2077/we/cli/internal/errs"
	"github.com/F2077/we/cli/internal/review"
)

func newReviewCommand(ctx *Context) *cobra.Command {
	reviewCmd := &cobra.Command{
		Use:   "review",
		Short: "the review tool: inspect a review result envelope",
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 0 {
				return errs.Usage("run we --help", "the following arguments are required: review_command")
			}
			return invalidChoice("review_command", args[0], []string{"result"})
		},
	}
	addFullFlag(ctx, reviewCmd)

	var compact bool
	var bucket, out string
	result := &cobra.Command{
		Use:   "result <file>",
		Short: "extract and number the findings from a review result envelope",
		Args:  exactArgs(1, "file"),
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx.Start("review result")
			bucketSet := cmd.Flags().Changed("bucket")
			if bucketSet && !contains(review.Buckets, bucket) {
				return invalidChoice("--bucket", bucket, review.Buckets)
			}
			if cmd.Flags().Changed("out") {
				ctx.OutPathSet = true
				ctx.OutPath = out
			}
			if compact && !ctx.JSON {
				return errs.New("WeError", errs.ExitUsage,
					"the compact projection is a JSON view; add --json", "--compact needs --json")
			}
			fileArg := args[0]
			var raw []byte
			var source string
			fromStdin := false
			if fileArg == "-" {
				fromStdin = true
				source = "stdin"
				data, err := io.ReadAll(ctx.In)
				if err != nil || !utf8.Valid(data) {
					msg := "cannot read the review result from stdin"
					if err != nil {
						msg += ": " + err.Error()
					}
					return errs.New("WeError", errs.ExitUsage,
						"pipe the review envelope to stdin or pass the output file path", "%s", msg)
				}
				raw = data
			} else {
				source = filepath.ToSlash(filepath.Clean(fileArg))
				data, err := os.ReadFile(fileArg)
				if err != nil || !utf8.Valid(data) {
					msg := "cannot read the review result file"
					if err != nil {
						msg += ": " + err.Error()
					}
					return errs.New("WeError", errs.ExitUsage,
						"pass the Workflow output file path or - for stdin", "%s", msg)
				}
				raw = data
			}
			data, lines, err := review.Process(raw, source, fromStdin, compact, bucket)
			if err != nil {
				return err
			}
			for _, line := range lines {
				ctx.Out.Say(line)
			}
			ctx.SetResult(errs.ExitOK, data)
			return nil
		},
	}
	result.Flags().BoolVar(&compact, "compact", false, "project each finding to its table fields; needs --json")
	result.Flags().StringVar(&bucket, "bucket", "", "emit only this bucket's findings; the JSON view keeps the full-round counts")
	result.Flags().StringVar(&out, "out", "", "write the full JSON payload to this UTF-8 file; stdout keeps its usual mode")
	reviewCmd.AddCommand(result)
	return reviewCmd
}
