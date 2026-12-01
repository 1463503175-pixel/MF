<div align="center">

<br>

<img src="source/assets/MF.png" width="104" alt="MF">

<h1>MF</h1>

<p><strong>从网格质量到流场洞察，让每一次仿真迭代都有据可循。</strong></p>
<p>融合 AutoMesh 与 AutoFluent 的一体化原生桌面工作台。将网格质量诊断、局部细化与 Fluent 保存解分析集中在同一应用中，贯通从网格到结构优化的工程工作。</p>

<a href="https://github.com/1463503175-pixel/MF/releases/download/v1.0.0/MF-Windows-x64.zip"><img alt="Download for Windows" src="https://img.shields.io/badge/Download%20for%20Windows-118BA5?style=for-the-badge&amp;logo=windows&amp;logoColor=white"></a>
<a href="docs/GETTING_STARTED.md"><img alt="Quick start" src="https://img.shields.io/badge/Quick%20start-24292F?style=for-the-badge"></a>

<br>

<a href="https://github.com/1463503175-pixel/MF/releases/tag/v1.0.0">v1.0.0 · Release</a> &nbsp;·&nbsp; <a href="#what-you-can-do">功能</a> &nbsp;·&nbsp; <a href="#explore-the-project">源码</a> &nbsp;·&nbsp; <a href="https://github.com/1463503175-pixel/MF/issues">问题反馈</a>

<sub>Windows x64 · ANSYS 2024 R2 · Mesh + Fluent HDF5</sub>

<br><br>

</div>

<img src="docs/media/brand.svg" width="100%" alt="From mesh to flow. From data to decisions.">

## One engineering suite

三个独立产品，同一工程理念。按当前任务选择对应工具；需要网格与流场集中分析时，使用 MF。

<table>
<tr>
<td width="33%" valign="top" align="center">
<a href="https://github.com/1463503175-pixel/AutoMesh"><img src="https://github.com/1463503175-pixel/AutoMesh/raw/main/docs/media/icon.png" width="64" alt="AutoMesh"></a><br>
<strong><a href="https://github.com/1463503175-pixel/AutoMesh">AutoMesh</a></strong><br>
<sub>MESH · R8.1.2</sub><br>
网格诊断与细化
</td>
<td width="33%" valign="top" align="center">
<a href="https://github.com/1463503175-pixel/AutoFluent"><img src="https://github.com/1463503175-pixel/AutoFluent/raw/main/assets/AutoFluent_icon_512.png" width="64" alt="AutoFluent"></a><br>
<strong><a href="https://github.com/1463503175-pixel/AutoFluent">AutoFluent</a></strong><br>
<sub>FLOW · 2.3</sub><br>
流场分析与诊断
</td>
<td width="33%" valign="top" align="center">
<a href="https://github.com/1463503175-pixel/MF"><img src="source/assets/MF.png" width="64" alt="MF"></a><br>
<strong><a href="https://github.com/1463503175-pixel/MF">MF</a></strong><br>
<sub>MESH + FLOW · v1.0.0 · 当前产品</sub><br>
网格 + 流场一体化
</td>
</tr>
</table>

## What you can do

<table>
<tr>
<td width="50%" valign="top">
<h3>01 &nbsp; Mesh intelligence</h3>
<b>定位网格质量问题</b>
<p>连接既有 Meshing，读取质量数据、异常单元与空间缺陷。</p>
</td>
<td width="50%" valign="top">
<h3>02 &nbsp; Controlled refinement</h3>
<b>控制局部与全局尺寸</b>
<p>按命名组配置尺寸和启用状态，审核发布，独立管理全局 ElementSize 及发送状态。</p>
</td>
</tr>
<tr>
<td width="50%" valign="top">
<h3>03 &nbsp; Flow intelligence</h3>
<b>从保存解提取流场证据</b>
<p>读取 Case/Data，分析片间、旁路、挡板、压力及可取得的物种和反应字段，保留原生 .set 导出。</p>
</td>
<td width="50%" valign="top">
<h3>04 &nbsp; Engineering history</h3>
<b>让设计改进可追溯</b>
<p>查看质量快照、仿真报告和历史对照，核对比较口径后评估变化。</p>
</td>
</tr>
</table>

## Engineering workflow

| Stage | 工作内容 |
|:--|:--|
| **01 — Mesh** | 连接既有 Workbench/Meshing，读取网格质量。 |
| **02 — Refine** | 审核并发布局部尺寸，用户决定重划网格。 |
| **03 — Solve** | 在 ANSYS Fluent 中设置物理工况并求解，保存 Case/Data。 |
| **04 — Analyze** | 在 MF 中读取保存解，生成报告。 |
| **05 — Compare** | 对照网格质量与仿真结果，建立优化依据。 |

## What's new · v1.0.0

- 一个原生桌面入口：集成网格诊断与 Fluent 离线分析。
- 保留已有工程能力：网格质量、命名组细化、Sizing 发布和质量历史。
- 集成保存解分析、报告历史、结果比较与原生 .set 导出入口。
- 运行资源随完整 ZIP 提供，必须保留相邻 fluent/ 目录。

[查看原始发布版本](https://github.com/1463503175-pixel/MF/releases/tag/v1.0.0) · [核验记录](docs/release_inventory.json)

## Get started

下载完整 MF-Windows-x64.zip，解压后确保 MF.exe 与 fluent/ 目录同层。网格操作与原生 .set 导出仍需本机相应 ANSYS 安装和许可。MF 不替代 ANSYS 求解器。

**[下载 MF-Windows-x64.zip](https://github.com/1463503175-pixel/MF/releases/download/v1.0.0/MF-Windows-x64.zip)** &nbsp;·&nbsp; [完整使用指南](docs/GETTING_STARTED.md)

## Explore the project

| Module | 入口 |
|:--|:--|
| 主程序 | [查看](MF.exe) |
| Go / Python 桌面与网格源码 | [查看](source/) |
| Fluent 分析引擎 | [查看](fluent/worker/) |
| V11 报告模板 | [查看](fluent/templates/report_v11/) |
| 随包运行环境 | [查看](fluent/runtime/) |
| 发布核验说明 | [查看](docs/RELEASE.md) |
| 文档与校验 | [快速开始](docs/GETTING_STARTED.md) · [SHA-256](SHA256SUMS.txt) · [发布核验清单](docs/release_inventory.json) |

<details>
<summary><strong>Release integrity &amp; engineering scope</strong></summary>

当前仓库以 2026-12-01 的 v1.0.0 发布 ZIP 为运行文件基准；桌面源码来自本次独立上传目录，未认证可逐字节重建 EXE。原始 ZIP 与新校验清单已核验；旧内置清单有 62 项换行符差异、4 项其他内容差异，均保留并记录。当前未重新完成 Windows 与 ANSYS 实机验收。

本项目为 ANSYS 辅助工程工具，并非 ANSYS 官方产品。保留原始数据来源和安全确认，不以静态检查代替物理验证。

</details>

---

<div align="center">

<strong>MF Engineering Suite</strong>

<sub><a href="https://github.com/1463503175-pixel/AutoMesh">AutoMesh</a> &nbsp; / &nbsp; <a href="https://github.com/1463503175-pixel/AutoFluent">AutoFluent</a> &nbsp; / &nbsp; <a href="https://github.com/1463503175-pixel/MF">MF</a></sub>

<sub>Mesh precision. Flow intelligence. Engineering evidence.</sub>

</div>
