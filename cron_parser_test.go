package CronjobParser

import (
	"testing"
)

func TestCronAgentImpl_Parse(t *testing.T) {
	c := CronAgentImpl{}
	c.Parse("resources/tests/crontab.ini")
	t.Logf("%v", c.file)
}

func TestNewCronLine(t *testing.T) {
	type args struct {
		line string
	}
	tests := []struct {
		name string
		args args
		want LineType
	}{
		{
			name: "Valid cron line",
			args: args{
				line: "*/5 * * * * echo 'hello world'",
			},
			want: Cron,
		},
		{
			name: "Commented cron line",
			args: args{
				line: "#*/5 * * * * echo 'hello world'",
			},
			want: CommentedCron,
		},
		{
			name: "Commented Not cron line",
			args: args{
				line: "#echo 'hello world'",
			},
			want: CommentNoCron,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NewCronLine(tt.args.line); got.Type != tt.want {
				t.Errorf("NewCronLine() = %v, want %v", got.Type, tt.want)
			}
		})
	}
}
