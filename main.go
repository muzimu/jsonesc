package main

import (
	"fmt"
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

加 -e / --escape 参数：转义
  jsonesc -e '{"name": "张三"}'
  输出："{\"name\": \"张三\"}"`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			input := args[0]
			if escape {
				// 转义：将 JSON 字符串转为带引号的转义字符串
				result := strconv.Quote(input)
				fmt.Println(result)
			} else {
				// 取消转义：去掉外层引号并解析转义序列
				result, err := unescape(input)
				if err != nil {
					return fmt.Errorf("unescape 失败: %w", err)
				}
				fmt.Println(result)
			}
			return nil
		},
	}

	rootCmd.Flags().BoolVarP(&escape, "escape", "e", false, "转义模式：将 JSON 字符串转义（默认为取消转义）")

	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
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
