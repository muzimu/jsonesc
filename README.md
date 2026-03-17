# jsonesc

JSON 字符串转义 / 取消转义命令行工具（Go + Cobra）

## 安装

```bash
go install github.com/muzimu/jsonesc@latest
```

或克隆后本地编译：

```bash
git clone https://github.com/muzimu/jsonesc.git
cd jsonesc
go build -o jsonesc .
```

## 使用

### 管道输入（逐行处理）

```bash
cat app_log.log | jq '.bodyString' | jsonesc
```

多行输入时每行独立处理，适合批量日志解析。

### 取消转义（默认）

将带转义的 JSON 字符串还原为可读 JSON：

```bash
jsonesc '"{\"name\":\"张三\",\"age\":20,\"desc\":\"他说：\\\"我喜欢编程\\\"\"}"'
```

输出：

```
{"name":"张三","age":20,"desc":"他说：\"我喜欢编程\""}
```

### 转义（加 `-e` 参数）

将普通 JSON 字符串转义为带引号的转义形式：

```bash
jsonesc -e '{"name": "张三", "age": 20}'
```

输出：

```
"{\"name\": \"张三\", \"age\": 20}"
```

## 参数

| 参数 | 说明 |
|------|------|
| `-e`, `--escape` | 转义模式（默认为取消转义） |
| `-h`, `--help` | 显示帮助 |

## License

MIT
