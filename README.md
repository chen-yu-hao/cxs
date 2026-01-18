# CXS - Claude Code Configuration Manager

一个用于管理多个 Claude Code API 配置的交互式命令行工具。

## 功能特点

- 🎨 彩色终端界面，层次分明
- ⌨️ 支持箭头键和数字键两种选择方式
- 📋 清晰显示当前使用的配置信息
- 🔄 一键切换不同的 API 配置
- 📁 配置文件存储在 `~/.cxs` 目录
- 🔐 API Key 自动脱敏显示

## 安装

### 方式一：从源码编译

```bash
# 克隆或下载项目

# 编译（如果遇到网络问题，使用中国镜像）
GOPROXY=https://goproxy.cn,direct go build -o cxs

# 将编译好的二进制文件移动到系统路径
sudo mv cxs /usr/local/bin/

# 或者移动到用户目录
mkdir -p ~/bin
mv cxs ~/bin/
# 确保 ~/bin 在你的 PATH 中
```

### 方式二：直接编译安装

```bash
GOPROXY=https://goproxy.cn,direct go install
```

## 配置文件

首次运行时，程序会在 `~/.cxs/apiConfig.json` 创建示例配置文件：

```json
{
  "currentConfig": "default",
  "configs": [
    {
      "name": "default",
      "url": "https://api.anthropic.com",
      "apiKey": "your-api-key-here"
    },
    {
      "name": "custom",
      "url": "https://custom-api.example.com",
      "apiKey": "your-custom-api-key"
    }
  ]
}
```

### 配置说明

- `currentConfig`: 当前激活的配置名称
- `configs`: 配置列表数组
  - `name`: 配置名称（唯一标识）
  - `url`: API 端点 URL
  - `apiKey`: API 密钥

### 添加新配置

编辑 `~/.cxs/apiConfig.json` 文件，在 `configs` 数组中添加新的配置项：

```json
{
  "currentConfig": "default",
  "configs": [
    {
      "name": "default",
      "url": "https://api.anthropic.com",
      "apiKey": "sk-ant-xxxxx"
    },
    {
      "name": "work",
      "url": "https://work-api.example.com",
      "apiKey": "sk-work-xxxxx"
    },
    {
      "name": "personal",
      "url": "https://personal-api.example.com",
      "apiKey": "sk-personal-xxxxx"
    }
  ]
}
```

## 使用方法

运行程序：

```bash
cxs
```

### 操作说明

1. **箭头键导航**：使用 ↑ 和 ↓ 键在配置列表中移动
2. **数字选择**：直接按数字键（1-9）快速选择对应配置
3. **确认选择**：按 Enter 键确认当前选中的配置
4. **退出程序**：按 ESC 或 Q 键退出

### 界面说明

```
╔════════════════════════════════════════════════════════════╗
║        Claude Code Configuration Manager (CXS)            ║
╚════════════════════════════════════════════════════════════╝

📍 Current Configuration:
────────────────────────────────────────────────────────────
  Name:   default
  URL:    https://api.anthropic.com
  APIKey: sk-a****xxxx
────────────────────────────────────────────────────────────

📋 Available Configurations:
────────────────────────────────────────────────────────────
→  1. default              │ https://api.anthropic.com
   2. work                 │ https://work-api.example.com
   3. personal             │ https://personal-api.example.com
────────────────────────────────────────────────────────────

💡 Instructions:
  • Use ↑/↓ arrow keys to navigate
  • Press Enter to select
  • Or type a number (1-9) to select directly
  • Press ESC or Q to quit
```

## 技术栈

- **语言**: Go
- **依赖**:
  - `github.com/eiannone/keyboard` - 键盘输入处理
  - `github.com/fatih/color` - 终端颜色输出

## 开发

### 项目结构

```
cxs-config-manager/
├── main.go           # 主程序文件
├── go.mod            # Go 模块定义
├── go.sum            # 依赖校验和
└── README.md         # 项目文档
```

### 本地开发

```bash
# 运行程序
go run main.go

# 编译
go build -o cxs

# 运行测试
go test ./...
```

## 常见问题

### Q: 如何备份配置？

A: 配置文件位于 `~/.cxs/apiConfig.json`，直接复制该文件即可备份。

### Q: 可以添加多少个配置？

A: 理论上没有限制，但为了界面美观和操作便捷，建议不超过 9 个配置（可以使用数字键快速选择）。

### Q: API Key 如何保护？

A:
- 配置文件权限为 0644，仅当前用户可写
- 界面显示时自动脱敏，只显示前 4 位和后 4 位
- 建议不要将配置文件提交到版本控制系统

### Q: 切换配置后如何生效？

A: 程序会立即更新 `~/.cxs/apiConfig.json` 中的 `currentConfig` 字段。你的应用程序需要读取这个配置文件来使用相应的 API 配置。

## 许可证

MIT License

## 贡献

欢迎提交 Issue 和 Pull Request！
