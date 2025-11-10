package CronjobParser

import (
	"bufio"
	"os"
	"regexp"
)

type LineType int

const (
	UnknownLine   LineType = -1
	CommentedCron LineType = 0
	CommentNoCron LineType = 1
	Cron          LineType = 2
)

var cronRegex = regexp.MustCompile(`^(?i:@(reboot|yearly|annually|monthly|weekly|daily|midnight|hourly)|\s*([0-5]?\d|\*|\*/?[1-5]?\d|[0-5]?\d-[0-5]?\d(?:,[0-5]?\d(?:-[0-5]?\d)?)*)\s+([0-2]?\d|\*|\*/?[0-2]?\d|[0-2]?\d-[0-2]?\d(?:,[0-2]?\d(?:-[0-2]?\d)?)*)\s+([1-3]?\d|\*|\*/?[1-3]?\d|[1-3]?\d-[1-3]?\d(?:,[1-3]?\d(?:-[1-3]?\d)?)*)\s+(1[0-2]|0?[1-9]|\*|\*/?[1-9]\d*|[1-9]-1[0-2](?:,[0-9]+-1[0-2])?)\s+([0-7]|\*|\*/?[1-7]|[0-7]-[0-7](?:,[0-7](?:-[0-7])?)*))\s+(.+)$`)

// CronLine Representation of a cron line
type CronLine struct {
	Line string
	Type LineType
}

func NewCronLine(line string) CronLine {
	isComment := line[0] == '#'
	lineToMatch := line
	if isComment {
		lineToMatch = line[1:]
	}

	isCronMatch := cronRegex.MatchString(lineToMatch)
	lineType := determineLineType(isComment, isCronMatch)

	return CronLine{
		Line: line,
		Type: lineType,
	}
}

func determineLineType(isComment, isCronMatch bool) LineType {
	if isComment && isCronMatch {
		return CommentedCron
	}
	if isComment && !isCronMatch {
		return CommentNoCron
	}
	if !isComment && isCronMatch {
		return Cron
	}
	return UnknownLine
}

// CronFile Representation of a cron file
type CronFile struct {
	Lines []CronLine
	Path  string
}

type CronAgent interface {
	Parse(path string) error
	Write() error
	Toggle(keyword string, enable bool)
}

type CronAgentImpl struct {
	file CronFile
}

func (c *CronAgentImpl) Parse(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer func(file *os.File) {
		err := file.Close()
		if err != nil {
		}
	}(file)

	scanner := bufio.NewScanner(file)
	var lines []CronLine

	for scanner.Scan() {
		line := scanner.Text()
		if len(line) > 0 {
			cronLine := NewCronLine(line)
			lines = append(lines, cronLine)
		}
	}

	if err := scanner.Err(); err != nil {
		return err
	}

	c.file = CronFile{
		Lines: lines,
		Path:  path,
	}

	return nil
}

func (c *CronAgentImpl) Write() error {
	file, err := os.Create(c.file.Path)
	if err != nil {
		return err
	}
	defer func(file *os.File) {
		err := file.Close()
		if err != nil {
		}
	}(file)
	for _, line := range c.file.Lines {
		_, err := file.WriteString(line.Line + "\n")
		if err != nil {
			return err
		}
	}
	return nil
}

func (c *CronAgentImpl) Toggle(keyword string, enable bool) {
	for i, line := range c.file.Lines {
		if line.Type == Cron {
			if enable {
				c.file.Lines[i].Line = line.Line[0:0] + keyword + line.Line[0:]
			} else {
				c.file.Lines[i].Line = line.Line[0:0] + line.Line[0:]
			}
		}

		if line.Type == CommentedCron {
			if !enable {
				c.file.Lines[i].Line = line.Line[0:0] + line.Line[0:]
			}
		}
	}
}
