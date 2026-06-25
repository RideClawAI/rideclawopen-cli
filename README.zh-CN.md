# RideClaw CLI

RideClaw CLI 是龙虾出行开放平台的公开命令行工具，用于通过终端调用机票、酒店、巴士和订单接口。CLI 使用 Bearer Token 认证，不包含 HMAC 签名逻辑。

[English README](README.md)

## 功能特性

- Bearer Token 认证：请求自动带上 `Authorization: Bearer <token>`。
- 跨平台二进制：支持 Linux、macOS、Windows。
- 多种输出格式：支持 `table`、`json`、`yaml`。
- 覆盖常用流程：机票查询、酒店查询、巴士查询、订单查询和取消。

## 安装

### Linux / macOS

```bash
curl -L https://github.com/RideClawAI/rideclawopen-cli/releases/latest/download/rideclaw-$(uname -s | tr '[:upper:]' '[:lower:]')-amd64 -o rideclaw
chmod +x rideclaw
sudo mv rideclaw /usr/local/bin/
```

### Windows

从 GitHub Release 下载 `rideclaw-windows-amd64.exe`。

### 本地源码构建

```bash
go mod download
make build
./bin/rideclaw --help
```

## 快速开始

先在开放平台控制台创建 Access Token：

https://open.longxiachuxing.com/console

保存 Token：

```bash
rideclaw login --token rdak_test_xxxxx
```

生产环境 Token 示例：

```bash
rideclaw login --token rdak_live_xxxxx --profile prod
```

配置完成后会写入：

```text
~/.rideclaw/config.yaml
```

## BaseURL 配置

默认 API 地址是：

```text
https://api.longxiachuxing.com
```

登录时指定：

```bash
rideclaw login --token rdak_test_xxxxx --base-url https://api.longxiachuxing.com
```

本地调试时可以指定本地 API：

```bash
rideclaw login --token rdak_test_xxxxx --base-url http://127.0.0.1:8080
```

临时覆盖配置文件：

```bash
RIDECLAW_BASE_URL=http://127.0.0.1:8080 rideclaw hotel search --city 深圳 --destination 东方科技大厦 --checkin 2026-06-24 --checkout 2026-06-25
```

也可以用环境变量临时覆盖 Token：

```bash
RIDECLAW_TOKEN=rdak_test_xxxxx rideclaw flight search --from PEK --to SHA --date 2026-07-01
```

## 常用命令

### 机票查询

```bash
rideclaw flight search --trip-mode domestic --trip-type oneway --from PEK --to SHA --date 2026-07-01
```

常用参数：

- `--trip-mode`：行程区域，`domestic` 或 `international`
- `--trip-type`：行程类型，`oneway` 或 `roundtrip`
- `--from`：出发城市三字码
- `--to`：到达城市三字码
- `--from-airport`：出发机场三字码，可选
- `--to-airport`：到达机场三字码，可选
- `--date`：出发日期，格式 `YYYY-MM-DD`
- `--return-date`：返程日期，往返时使用
- `--cabin-class`：舱位，默认 `economy`
- `--adult`、`--child`、`--infant`：乘客数量

### 酒店查询

```bash
rideclaw hotel search --city 深圳 --destination 东方科技大厦 --checkin 2026-06-24 --checkout 2026-06-25
```

注意：

- `--destination` 是必填参数，表示城市、区域、商圈、地标或酒店名。
- `--checkout` 日期格式必须是 `YYYY-MM-DD`，例如 `2026-06-25`。
- `--city` 是 `--adcode` 的便捷别名，可以传中文城市名或行政区划代码。

筛选示例：

```bash
rideclaw hotel search \
  --city 深圳 \
  --destination 东方科技大厦 \
  --checkin 2026-06-24 \
  --checkout 2026-06-25 \
  --room-count 1 \
  --adult-count 2 \
  --sort-by distance \
  --min-price 300 \
  --max-price 1000 \
  --star-levels 4,5 \
  --has-wifi \
  --has-parking \
  -o json
```

### 巴士查询

```bash
rideclaw bus search --start-city-code 440300 --end-city-code 440100 --date 2026-07-01
```

也可以使用兼容别名：

```bash
rideclaw bus search --from 440300 --to 440100 --date 2026-07-01
```

常用参数：

- `--start-city-code`：出发城市代码
- `--end-city-code`：到达城市代码
- `--date`：出发日期，格式 `YYYY-MM-DD`
- `--start-addr`、`--start-lng`、`--start-lat`：出发地地址和经纬度
- `--end-addr`、`--end-lng`、`--end-lat`：到达地地址和经纬度
- `--sort-by`：排序方式，`dep_time`、`price` 或 `distance`

### 订单查询

```bash
rideclaw order get --id ORDER_ID
```

### 订单取消

```bash
rideclaw order cancel --id ORDER_ID --reason "行程变更"
```

## 输出格式

默认输出为表格：

```bash
rideclaw hotel search --city 深圳 --destination 东方科技大厦 --checkin 2026-06-24 --checkout 2026-06-25
```

输出 JSON：

```bash
rideclaw hotel search --city 深圳 --destination 东方科技大厦 --checkin 2026-06-24 --checkout 2026-06-25 -o json
```

输出 YAML：

```bash
rideclaw flight search --from PEK --to SHA --date 2026-07-01 -o yaml
```

## 调试

使用 `--debug` 打印请求和响应调试信息。Token 会被掩码显示，不会完整输出。

```bash
rideclaw hotel search --city 深圳 --destination 东方科技大厦 --checkin 2026-06-24 --checkout 2026-06-25 --debug
```

## 开发

```bash
go mod download
npm install
make test
make build
make docs
make build-all
```

常用命令：

- `make test`：运行 Go 测试
- `make build`：构建当前平台二进制到 `bin/rideclaw`
- `make build-all`：构建 Linux、macOS、Windows 发布包
- `make docs`：生成 `docs/USER_GUIDE.md`

## 文档

- [用户手册](docs/USER_GUIDE.md)
- [API 参考](docs/API_REFERENCE.md)

## License

MIT
