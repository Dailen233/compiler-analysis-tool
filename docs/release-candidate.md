# Release Candidate 发布说明 — `v1.0.0-rc.1`

## 1. 版本概况

- **候选版本号**：`v1.0.0-rc.1`
- **开发分支**：`feat/release-readiness`（等待独立最终验收后再决定合并 `main` 与打正式标签）
- **核心定位**：面向编译原理教学与课程实验的独立可运行语法分析组合工作台（Go 标准库后端 + Vue 3 / TypeScript / CodeMirror 6 前端）。

## 2. 构建产物与校验

通过 `./scripts/build-release.sh` 在本地即可一键产出零外部运行时依赖的独立单文件程序：

- `dist/release/compiler-analysis-tool-linux-amd64`（约 7.1 MB，静态链接 ELF 64-bit，已在本机 Ubuntu Linux 实测同源运行与全场景 Chrome E2E 验收）
- `dist/release/compiler-analysis-tool-windows-amd64.exe`（约 7.3 MB，PE32+ x86-64，已完成交叉编译与 SHA256 校验；因本机为 Linux 环境，**尚未在 Windows 实机运行验证**）
- `dist/release/SHA256SUMS.txt`

## 3. 依赖安全审计状态

- **生产运行依赖（`npm audit --omit=dev`）**：`0 vulnerabilities`（后端纯 Go 标准库，无第三方 Go 依赖）。
- **前端开发依赖（`npm audit`）**：已从 B5 的 `12 vulnerabilities (2 critical, 2 high, 8 moderate)` 降至 `5 moderate (0 critical, 0 high)`，并已将 `lucide-vue-next` 迁移至官方 `@lucide/vue`。
- **剩余开发依赖说明**：剩余 5 条 moderate 均来自单一开发测试链 `@vue/test-utils@2.6.0 -> js-beautify@2.x -> editorconfig/glob -> minimatch`（仅用于本地 Vitest 测试运行，不进入 `dist/` 生产构建与嵌入式二进制）。待上游 `js-beautify` 更新依赖后可通过常规升级清除。

## 4. 正式发布前人工确认清单

1. 审查 `feat/release-readiness` 相对 `main` 的完整变更与 GitHub Actions CI 状态。
2. 如需向 Windows 用户分发 `compiler-analysis-tool-windows-amd64.exe`，请在真实 Windows 10/11 机器上执行一次启动与浏览器冒烟验证。
3. 确认是否通过 PR 合并至 `main`，并由仓库维护者手动创建正式版本标签（如 `v1.0.0`）触发 `.github/workflows/release-build.yml`。
4. 确认公开仓库不含 `private/` 目录、个人学号、真实姓名或内部资料。
