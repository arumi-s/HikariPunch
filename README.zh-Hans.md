<p align="center" style="text-align: center">
  <img src="./frontend/src/assets/images/logo-hikari.png" width="55%" alt="HikariPunch"><br/>
</p>

一个轻量级自动点击应用程序，基于 Wails 构建。可配置多个点位，并通过键盘快捷键触发自动点击。

<div align="center">
<strong>
<samp>

[English](README.md) · [简体中文](README.zh-Hans.md)

</samp>
</strong>
</div>

## 功能特性

- **配置文件管理**：创建、编辑、复制和删除包含多个点位的配置文件
- **键盘快捷键**：为特定屏幕位置分配按键（A-Z）以触发点击
- **可配置间隔**：设置自定义点击间隔（最小 10 毫秒）或单次点击模式
- **百分比坐标**：点位以百分比存储，兼容多显示器环境
- **实时配置监控**：自动检测磁盘上配置文件的变化
- **主题支持**：浅色、深色和跟随系统主题选项
- **平台**：目前仅支持 Windows

## 使用方法

### 创建配置文件

1. 启动 HikariPunch
2. 点击工具栏中的 **"+"** 按钮创建新配置文件
3. 为配置文件输入描述性名称

### 添加点位

1. 从下拉菜单中选择一个配置文件
2. 点击底部的 **"+"** 添加新位置
3. 为每个位置配置：
   - **按键**：点击键盘按钮，然后按下一个键（A-Z）进行分配
   - **鼠标**：点击鼠标指针按钮，然后在屏幕上点击以捕获坐标
   - **X/Y**：微调坐标（屏幕宽度/高度的 0-100%）
   - **间隔**：设置点击间隔（毫秒），0 表示单次点击
   - **备注**：添加可选描述

### 激活自动点击

1. 确保所有位置都已正确配置
2. 如有更改，请点击 **保存**
3. 将 **"激活"** 开关切换到开启状态
4. 按住分配的按键以触发自动点击
5. 松开按键以停止点击

### 设置

点击设置图标（⚙️）进行配置：

- **主题**：在系统、深色或浅色模式之间选择
- **默认间隔**：为新位置设置默认点击间隔
- **配置文件夹**：更改配置文件的存储位置

### 关于杀毒软件误报

本应用使用 `robotgo` 库来实现全局键盘监听和模拟鼠标点击，这是其自动点击功能的核心。由于这些行为，部分杀毒软件或安全工具可能会将 HikariPunch 标记为可疑程序（例如：键盘记录器或恶意软件）。**这是一个误报。**
本应用完全开源，欢迎您随时审查代码以验证其安全性。如果遇到问题，您可能需要在您的杀毒软件设置中为 HikariPunch 添加例外或信任。

## 待办事项

以下功能和改进计划在未来版本中实现：

### 1. 真正的跨平台支持
虽然应用程序使用了跨平台框架（Wails、Go）构建，但仍需要在 macOS 和 Linux 上进行充分的测试和优化。目前，应用程序主要在 Windows 上开发和测试。可能存在特定平台的问题，特别是：
- 不同操作系统上键盘钩子行为的差异
- 多显示器设置下的屏幕坐标处理
- 权限要求（macOS 上的辅助功能权限、Linux 上的输入捕获）

### 2. GitHub CI/CD 流水线
尚未实现通过 GitHub Actions 进行自动化构建。由于 `robotgo` 依赖 C++ 编译（CGO），设置 CI/CD 非常复杂，需要：
- 特定平台的构建环境（Windows、macOS、Linux）
- C/C++ 工具链安装
- 交叉编译配置
- 平台特定的代码签名（特别是 macOS）

欢迎在此领域做出贡献和提供专业知识！

### 3. 国际化 (i18n)
应用程序目前仅支持英文界面。计划支持的语言包括：
- 中文（简体和繁体）
- 日语

这需要在前后端实现完善的国际化框架。

## 技术栈

### 后端
- **框架**：[Wails v2](https://wails.io/) - Go + Web UI 框架
- **语言**：[Go 1.23+](https://go.dev/)
- **库**：
  - [robotgo](https://github.com/go-vgo/robotgo) - 跨平台鼠标/键盘控制
  - [gohook](https://github.com/robotn/gohook) - 全局键盘/鼠标事件钩子
  - [fsnotify](https://github.com/fsnotify/fsnotify) - 文件系统通知
  - [uuid](https://github.com/google/uuid) - UUID 生成

### 前端
- **框架**：[Svelte 5](https://svelte.dev/)（使用 runes）
- **语言**：[TypeScript](https://www.typescriptlang.org/)
- **构建工具**：[Vite](https://vitejs.dev/)
- **包管理器**：[pnpm](https://pnpm.io/)
- **样式**：[TailwindCSS](https://tailwindcss.com/)
- **UI 组件**：[shadcn-svelte](https://www.shadcn-svelte.com/)
- **图标**：[Lucide](https://lucide.dev/)
- **应用标志**：[BlueArchive-style Logo Generator](https://symbolon.pages.dev/)
- **应用图标**：蔚蓝档案 - 橘光

## 从源码构建

### 前置要求
- Go 1.23 或更高版本
- Node.js 22+ 和 pnpm
- Wails v2 CLI
- C 编译器

### C 编译器要求 (重要！)
本项目使用了 `robotgo`，它依赖 CGO，因此需要一个 C/C++ 编译器（如 `gcc`）才能成功构建。

- **在 Windows 上**: 您必须安装一个与 `gcc` 兼容的编译器。推荐的方式是通过 MSYS2 或独立安装包安装 **MinGW-w64**。或者，您可以安装 **Zig** 并通过设置环境变量 `CC=zig cc` 和 `CXX=zig c++` 来让 Go 使用它作为 C 编译器。如果没有正确配置 C 编译器，构建将会失败。
- **在 macOS/Linux 上**: `gcc` 或 `clang` 通常会随着 Xcode 命令行工具 (macOS) 或 build-essential 包 (Linux 发行版) 一起安装。

### 开发模式
```bash
# 安装前端依赖
pnpm install

# 以开发模式运行
wails dev
```

### 生产构建
```bash
# 为当前平台构建
wails build

# 可执行文件将位于 build/bin 目录中
```

## 参考资料

- [Wails 文档](https://wails.io/docs/introduction)
- [Svelte 5 文档](https://svelte.dev/docs/svelte/overview)
- [robotgo 文档](https://github.com/go-vgo/robotgo)
- [TailwindCSS 文档](https://tailwindcss.com/docs)

## 作者

**桜有海**
- GitHub：[@arumi-s](https://github.com/arumi-s)

## 许可证

请查看代码仓库获取许可证信息。