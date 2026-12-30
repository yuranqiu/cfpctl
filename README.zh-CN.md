# cfpctl

[English](README.md) · [简体中文](README.zh-CN.md)

在终端按 CCF 等级和方向筛选会议，查看官方投稿时间、管理关注列表、导出日历。直接运行 `cfpctl` 打开交互界面。

## 安装

从 [GitHub Releases](https://github.com/yuranqiu/cfpctl/releases/latest) 下载对应平台与 CPU 的压缩包，用同版本的 `checksums.txt` 核对 SHA256。Windows 解压 ZIP 后运行 `.\cfpctl.exe version`。macOS 和 Linux 解压 tar.gz 后运行 `./cfpctl version`。把可执行文件所在目录加入 PATH，即可使用下面的命令。

也可用 Go 1.26.5 或更新版本从源码安装。

```sh
go install github.com/yuranqiu/cfpctl@latest
```

## 查会与规划

`show --year` 优先按届次年份筛选。轮次没有标明届次时使用投稿年份。`upcoming --year` 总是按截止时间所在年份筛选。`show` 显示时间和 UTC 偏移量，AoE 为 UTC−12。

```sh
cfpctl list --ccf A --field ai
cfpctl search cvpr
cfpctl show sigkdd --year 2027
cfpctl upcoming --within 90d --ccf A
cfpctl upcoming --year 2026
cfpctl timeline --within 6m
cfpctl plan --field ai --next 6m
cfpctl compare icml iclr neurips
cfpctl stats
cfpctl version
```

交互界面中，`/` 搜索，`Enter` 看详情，`Esc` 返回，`j/k` 或方向键滚动，`f` 切换方向，`s` 切换排序，`w` 切换关注，`Tab` 查看关注列表，`q` 退出。命令别名为 `s`、`up`、`tl`、`w` 和 `wl`。使用 `cfpctl completion-help` 配置补全。

## 关注、日历与提醒

```sh
cfpctl watch acl
cfpctl watchlist
cfpctl calendar export --remind 7d,24h -o deadlines.ics
cfpctl calendar export --all --ccf A -o ccf-a.ics
cfpctl unwatch acl
cfpctl remind set acl --before 7d,24h
cfpctl remind list
cfpctl remind check
cfpctl notify setup --help
cfpctl notify status
```

日历默认导出关注的会议。`--all`、`--ccf` 或 `--field` 从全部会议中选择。提醒和关注独立，使用 `cfpctl remind remove acl` 清除提醒。时间间隔支持正整数天、月（30 天）、年（365 天），提醒也支持小时。

`notify setup` 可配置 Telegram 或接收 JSON POST 的 HTTPS Webhook。`notify test` 会实际发送测试消息。`remind check` 默认预览前后 3 天的提醒，显式使用 `remind check --send` 会发送过去 24 小时内到期的提醒。可用系统计划任务每天运行一次。重复运行会重复发送。通知凭据以明文保存在用户配置目录的 `cfpctl/notify.yaml`。

## 数据范围与更新

2026 年 12 月 31 日内嵌[数据快照](https://github.com/yuranqiu/cfpctl-data/commit/4baa6333e4a2385275e3989035eaabd16aeaf607)含 10 个类别、327 场会议，CCF A/B/C 分别为 58/130/139。238 场有录用率，12 场有分轨，3 场有滚动评审信息，12 场带维护者的 `verified` 标记。按北京时间当天零点计算，45 场至少有一条未来投稿截止记录，含分轨。请按届次和分轨查阅官方征稿页。

`update` 下载并校验完整快照，24 小时内可用 `--force` 重新下载。命令优先读取用户配置目录下的 `cfpctl/data.zip`，首次使用或缓存损坏时读取内嵌数据。首次 `diff` 建立基线，后续调用对比未来投稿与摘要截止时间并更新基线。

```sh
cfpctl diff
cfpctl update
cfpctl diff
cfpctl validate
cfpctl validate --data-dir ../cfpctl-data
```

`validate` 默认校验内嵌数据。用 `--data-dir` 指定克隆到本地的[数据仓](https://github.com/yuranqiu/cfpctl-data)。

## 开发与每日更新

Go 版本见 `go.mod`，CI 使用 Python 3.12 和 3.14。在相邻目录克隆数据仓后执行以下命令。

```sh
go vet ./...
go test ./...
go build
go run . validate --data-dir ../cfpctl-data
python -m pip install -r scripts/requirements.txt
python -m unittest discover -s scripts/tests
python scripts/update_official.py --data-dir ../cfpctl-data --report ../official.json --summary ../official.md --cache-dir ../pages
python scripts/audit_coverage.py --report ../official.json --ccf A
```

官网更新脚本默认生成报告。`--slug` 限定会议，`--offline` 重放快照，`--apply` 写入证据充分、能唯一匹配现有届次与分轨的变更。`ok` 表示本次提取的截止时间匹配成功。缺时区、轮次不明、新届次等需人工复核。通知只公布日期时保留日期精度。自动匹配状态与 `verified` 分开统计。

[每日工作流](https://github.com/yuranqiu/cfpctl/actions/workflows/daily-update.yml)计划在 UTC 00:17（北京时间 08:17）执行，手动运行默认只生成报告。工作流测试脚本、抓取官网、校验 YAML，并将有证据的变更提交到数据仓的 `auto/official-update` PR。维护者复核合并，发布时再同步内嵌数据。报告和网页快照保留 30 天。跨仓写入需要在应用仓配置 `CFPCTL_DATA_TOKEN`，授予数据仓 Contents 与 Pull requests 读写权限。

## 许可证

MIT
