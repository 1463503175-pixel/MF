<div align="center">

<img src="source/assets/MF.png" width="96" alt="MF">

<h1>MF · 网格与仿真工作台</h1>

<p>连接 ANSYS Workbench，诊断网格质量，分析 Fluent 保存解。</p>

<a href="https://github.com/1463503175-pixel/MF/archive/refs/heads/main.zip">下载完整 Windows 包</a> · <a href="#快速开始">快速开始</a> · <a href="source/">查看源码</a> · <a href="https://github.com/1463503175-pixel/MF/issues">问题反馈</a>

<p><sub>Windows x64 · ANSYS 2024 R2 · Fluent HDF5</sub></p>

</div>

## 功能

| 工作区 | 用途 |
| --- | --- |
| 局部细化 | 按命名组设置网格尺寸，审核后发布到 Meshing。 |
| 质量诊断与分析 | 查看网格质量、标记异常单元、比较质量快照。 |
| 仿真分析 | 读取 Fluent 保存解，生成分析报告，打开历史报告并比较结果。 |

## 快速开始

1. 下载完整 ZIP 并解压，在解压后的目录中运行 `MF.exe`。保留相邻的 `fluent/` 目录。
2. **网格诊断**：先打开 Workbench 中的目标工程，在 MF 中点击「连接 Workbench」，选择网格系统。
3. **仿真分析**：在「仿真分析」中选择 Fluent H5 文件，点击「开始分析」。结果生成后可打开报告，或从「历史记录」查看。

## 仓库结构

| 路径 | 内容 |
| --- | --- |
| [`MF.exe`](MF.exe) | Windows 程序入口 |
| [`source/`](source/) | 桌面程序源码、Workbench 桥接脚本和测试 |
| [`fluent/`](fluent/) | Fluent 分析引擎、报告模板和随附运行环境 |
