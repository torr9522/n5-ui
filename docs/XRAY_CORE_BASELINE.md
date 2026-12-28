# N5-UI Xray 核心长期基线与源码溯源

## 1. 固定运行时契约
- **Xray 版本**：`Xray 26.5.3 Custom`（Linux amd64）
- **固定 `xray` 主程序 SHA256**：`128f9c34811ee74b3770eef7010d011e3946e85dfab28f2ed1804e380461b05e`
- **运行时位置**：`/usr/local/x-ui/bin/xray-linux-amd64`（由 `xray/process.go` 调度，与根目录 `go.mod` 编译出的面板 `x-ui` 为两个独立二进制）。
- **公开获取地址**：每个正式 Release 均附带 `Xray-linux-64.zip`（含 `xray`、`geoip.dat`、`geosite.dat`）及 `SHA256SUMS`；不可变基线归档位于 `https://github.com/torr9522/n5-ui/releases/download/v0.2.0/Xray-linux-64.zip`。

## 2. 四维度可复现性核实（实测真相）

| 核实维度 | 状态 | 说明 |
|---|---|---|
| 1. 面板 `x-ui` 源码可从 GitHub 独立重编 | **YES** | 根目录 `go.mod` + Go `1.26.0` + CGO，详见 `AGENTS.md` |
| 2. 固定 Xray 二进制可从 GitHub Release 无认证直接取得 | **YES** | 正式 Release 资产 `Xray-linux-64.zip` + `SHA256SUMS` |
| 3. 自定义 Xray 核心源码已在仓库内且可独立继续二开 | **YES** | 完整源码位于仓库 `xray-core/` 独立 Go module，无需本地私密补丁 |
| 4. `xray-core/` 使用标准构建命令是否逐字节复现当前发布核心 | **NO（源码可独立编译二开；正式版锁定早期 Golden 二进制）** | 见下方构建与核对说明 |

- `xray-core/` 源码可在全新环境使用 Go 1.26.0 独立编译通过（产物为 `Xray 26.5.3 Custom`，使用 `-trimpath -buildvcs=false -ldflags "-s -w -buildid="` 产出 SHA256 `823f2387d4f858b2ec5e562bed08aa5a797bafcb97560fec452fa453fcc014cd`），可用于后续继续二开。
- 但当前正式发布继续锁定不可变 Golden 二进制 `128f9c34811ee74b3770eef7010d011e3946e85dfab28f2ed1804e380461b05e`（托管于 `v0.2.0/Xray-linux-64.zip` 并在每个正式 Release 同步上传），原二进制采用早期构建参数，与上述命令并非逐字节一致；未获明确升级授权时严禁替换该固定核心。

## 3. N5 固定 Xray 核心二开内容（`xray-core/`）
1. **访问 IP 日志兼容**：支持面板单端口访问 IP 统计所需的 Xray access log 格式。
2. **稳定基线锁定**：N5 面向 Legacy Shadowsocks（`aes-256-gcm`）及其他主流协议，刻意不引入 SS2022 传输改动，避免对既有稳定生产线路引入未知变量。


## 4. 从 `xray-core/` 编译与校验命令
```bash
cd xray-core
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
  go build -trimpath -buildvcs=false -ldflags "-s -w -buildid=" \
  -o ../bin/xray-linux-amd64 ./main
../bin/xray-linux-amd64 version
sha256sum ../bin/xray-linux-amd64
```
