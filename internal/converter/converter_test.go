package converter

import "testing"

func TestConvertMarkdownToSlack(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "heading and emphasis",
			in:   "# Launch notes\nUse **bold** and *italic* text.",
			want: "*Launch notes*\nUse *bold* and _italic_ text.",
		},
		{
			name: "links and images",
			in:   "Read [docs](https://example.com/docs) and see ![chart](https://example.com/chart.png).",
			want: "Read <https://example.com/docs|docs> and see <https://example.com/chart.png|chart>.",
		},
		{
			name: "lists",
			in:   "- One\n  - Two\n1. First\n2. Second",
			want: "• One\n  • Two\n1. First\n1. Second",
		},
		{
			name: "task lists",
			in:   "- [ ] Todo\n- [x] Done",
			want: "• ☐ Todo\n• ☑ Done",
		},
		{
			name: "quote",
			in:   "> **Heads up**",
			want: "> *Heads up*",
		},
		{
			name: "code blocks preserve content",
			in:   "```go\nfunc main() {\n\tfmt.Println(\"hi\")\n}\n```",
			want: "```\nfunc main() {\n\tfmt.Println(\"hi\")\n}\n```",
		},
		{
			name: "tables become aligned code blocks",
			in:   "| Feature | Owner | Status |\n| --- | --- | --- |\n| API | Ken | Done |\n| Frontend | Sam | In progress |",
			want: "```\nFeature  | Owner | Status     \n---------+-------+------------\nAPI      | Ken   | Done       \nFrontend | Sam   | In progress\n```",
		},
		{
			name: "tables without outer pipes become aligned code blocks",
			in:   "Feature | Notes\n--- | ---\nCopy | supports escaped \\| pipes",
			want: "```\nFeature | Notes                   \n--------+-------------------------\nCopy    | supports escaped | pipes\n```",
		},
		{
			name: "inline code not converted",
			in:   "Do not convert `**this**` but convert **this**.",
			want: "Do not convert `**this**` but convert *this*.",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Convert(tt.in)
			if got != tt.want {
				t.Fatalf("Convert() = %q, want %q", got, tt.want)
			}
		})
	}
}
