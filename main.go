package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
)

func main() {
	var escape bool

	rootCmd := &cobra.Command{
		Use:   "jsonesc [json string]",
		Short: "JSON string escape / unescape tool",
		Long: `jsonesc — JSON 字符串转义工具（双向）

默认行为：取消转义（unescape）
  jsonesc '"{\"name\":\"张三\"}"'
  输出：{"name": "张三"}

支持管道输入（逐行处理）：
  cat app.log | jq '.bodyString' | jsonesc

加 -e / --escape 参数：转义
  jsonesc -e '{"name": "张三"}'
  输出："{\"name\": \"张三\"}"`,
		// 0 个参数时走管道，1 个参数时走命令行，其余报错
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 1 {
				// 命令行参数模式
				return process(args[0], escape)
			}

			// 管道 / stdin 模式
			stat, _ := os.Stdin.Stat()
			if (stat.Mode() & os.ModeCharDevice) != 0 {
				// stdin 是终端，没有管道也没有参数 → 显示帮助
				return cmd.Help()
			}
			return processReader(os.Stdin, escape)
		},
	}

	rootCmd.Flags().BoolVarP(&escape, "escape", "e", false, "转义模式：将 JSON 字符串转义（默认为取消转义）")

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

// process 处理单行输入并输出结果。
func process(input string, escape bool) error {
	if escape {
		fmt.Println(strconv.Quote(input))
		return nil
	}
	result, err := unescape(input)
	if err != nil {
		return fmt.Errorf("unescape 失败: %w", err)
	}
	fmt.Println(result)
	return nil
}

// processReader 逐行读取 reader，对每行执行 escape/unescape。
func processReader(r io.Reader, escape bool) error {
	scanner := bufio.NewScanner(r)
	// 支持超长行（最大 10 MB）
	buf := make([]byte, 0, 64*1024)
	scanner.Buffer(buf, 10*1024*1024)

	for scanner.Scan() {
		line := scanner.Text()
		if err := process(line, escape); err != nil {
			// 单行失败时打印错误但继续处理后续行
			fmt.Fprintf(os.Stderr, "警告: %v\n", err)
		}
	}
	return scanner.Err()
}

// unescape 处理带外层引号的转义 JSON 字符串，也兼容不带外层引号的情况。
func unescape(s string) (string, error) {
	trimmed := strings.TrimSpace(s)

	// 如果有外层双引号，直接用 strconv.Unquote 解析
	if strings.HasPrefix(trimmed, `"`) && strings.HasSuffix(trimmed, `"`) {
		result, err := strconv.Unquote(trimmed)
		if err == nil {
			return result, nil
		}
	}

	// 没有外层引号，手动替换常见转义序列
	result := strings.NewReplacer(
		`\"`, `"`,
		`\\`, `\`,
		`\/`, `/`,
		`\n`, "\n",
		`\r`, "\r",
		`\t`, "\t",
	).Replace(trimmed)
	return result, nil
}
