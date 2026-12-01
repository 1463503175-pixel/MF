<div align="center">

<br>

<img src="source/assets/MF.png" width="112" alt="MF">

<h1>MF</h1>

<h3>From mesh to flow. From data to decisions.</h3>

<p><strong>从网格质量到流场洞察，让每一次仿真迭代都有据可循。</strong></p>

<p>融合 AutoMesh 与 AutoFluent 的一体化工程分析工作台。<br>
为 ANSYS Workbench、Meshing 与 Fluent 的工程工作流打造。</p>

<a href="https://github.com/1463503175-pixel/MF/releases/download/v1.0.0/MF-Windows-x64.zip"><img alt="Download for Windows" src="https://img.shields.io/badge/Download%20for%20Windows-087A91?style=for-the-badge&amp;logo=windows&amp;logoColor=white"></a>
<a href="docs/GETTING_STARTED.md"><img alt="Quick start" src="https://img.shields.io/badge/Quick%20start-24292F?style=for-the-badge"></a>

<br>

<a href="https://github.com/1463503175-pixel/MF/releases/tag/v1.0.0">Release v1.0.0</a> &nbsp;·&nbsp; <a href="source/">桌面源码</a> &nbsp;·&nbsp; <a href="fluent/worker/">分析引擎</a> &nbsp;·&nbsp; <a href="https://github.com/1463503175-pixel/MF/issues">问题反馈</a>

<sub>Windows x64 &nbsp; / &nbsp; ANSYS Workbench 2024 R2 &nbsp; / &nbsp; Fluent HDF5 &nbsp; / &nbsp; Native desktop</sub>

<br><br>

</div>

<img src="docs/media/brand.svg" width="100%" alt="From discrete geometry to continuous flow.">

## One workspace. Two engines.

**网格决定计算的基础，流场揭示设计的表现。**

MF 将原本分离的网格诊断与仿真结果分析整合进同一原生桌面应用。前端复用已有 Workbench 工程进行网格质量检查与受控局部细化；后端从 Fluent 保存解读取原生数据，追踪气体的分配、均匀性与压力损失。

<table>
<tr>
<td width="50%" valign="top">
<h3>Mesh intelligence</h3>
<b>AutoMesh · 网格诊断与优化</b>
<p>定位异常单元，审核命名组及局部尺寸，记录质量分布、历史快照和优化前后差异。</p>
<a href="source/">Explore the mesh engine →</a>
</td>
<td width="50%" valign="top">
<h3>Flow intelligence</h3>
<b>AutoFluent · 流场诊断与分析</b>
<p>读取 Fluent H5 保存解，分析晶圆片间、旁路、挡板孔位、压力及可取得的物种和反应数据。</p>
<a href="fluent/worker/">Explore the flow engine →</a>
</td>
</tr>
</table>

## What you can do

<table>
<tr>
<td width="50%" valign="top">
<h3>01 &nbsp; Inspect</h3>
<b>理解网格质量</b>
<p>采集实际质量指标，筛选与标记异常单元，观察分布和空间缺陷。</p>
</td>
<td width="50%" valign="top">
<h3>02 &nbsp; Refine</h3>
<b>让局部优化可控</b>
<p>按命名组设置局部尺寸，审核后发布 Sizing，独立管理全局尺寸及发送状态。</p>
</td>
</tr>
<tr>
<td valign="top">
<h3>03 &nbsp; Analyze</h3>
<b>从保存解提取工程证据</b>
<p>读取 Case/Data，结合几何分区、原生通量和可取得的求解场，输出流量、压力和均匀性分析。</p>
</td>
<td valign="top">
<h3>04 &nbsp; Compare</h3>
<b>衡量结构改进</b>
<p>保存质量快照与仿真报告，对照不同方案；核对统计口径后再判断实际改善。</p>
</td>
</tr>
</table>

## Engineering workflow

| 阶段 | MF 提供的能力 |
|:--|:--|
| **01 — Mesh** | 连接已有 Workbench/Meshing，扫描几何和网格质量。 |
| **02 — Refine** | 生成、审核并发布局部尺寸控制；由用户决定重新划分网格。 |
| **03 — Solve** | 在 ANSYS Fluent 中完成物理设置与求解，保存 Case/Data。 |
| **04 — Analyze** | 在 MF 中导入保存解，生成流场分析报告；支持独立 Case 设置导出。 |
| **05 — Compare** | 复用历史网格快照和仿真报告，建立下一轮优化依据。 |

> MF 辅助网格和仿真分析，不代替 ANSYS 求解器。保存解分析可以离线进行；从 Case 原生导出 .set 需要可用的 Fluent 安装及许可证。

## Get started

1. 下载 [**MF-Windows-x64.zip**](https://github.com/1463503175-pixel/MF/releases/download/v1.0.0/MF-Windows-x64.zip)。
2. 完整解压到本地可写目录，确保 `MF.exe` 与 `fluent/` 位于同一层。
3. 双击运行。网格工作进入 Workbench 连接和质量诊断；流场工作进入仿真分析并导入 H5。

**请下载完整 ZIP，不要只下载 EXE。**

[完整使用指南 →](docs/GETTING_STARTED.md)

## Explore the project

| 模块 | 入口 |
|---|---|
| Windows application | [MF.exe](MF.exe) · [完整发布包](https://github.com/1463503175-pixel/MF/releases/tag/v1.0.0) |
| Mesh engine & desktop | [Go / Python 源码](source/) |
| Flow engine | [Fluent 分析模块](fluent/worker/) |
| Reporting | [V11 报告模板](fluent/templates/report_v11/) |
| Runtime | [随包 Python / NumPy / h5py](fluent/runtime/) |
| Release integrity | [发布核验说明](docs/RELEASE.md) · [SHA-256](SHA256SUMS.txt) |

<details>
<summary><strong>Release provenance &amp; engineering scope</strong></summary>

当前版本为 v1.0.0（2026-12-01）。仓库的 MF.exe 和 fluent/ 以官方发布 ZIP 原始字节为准；桌面源码来自本次独立上传的源码目录，未认证可逐字节重建发布 EXE。

发布 ZIP 与仓库同步后的文件 SHA-256 均已核验。原包自带清单有 62 项换行符差异及 4 项其他内容差异，原清单与实际发布文件均原样保留，详细记录见 [发布核验说明](docs/RELEASE.md)。

静态语法检查和包完整性验证不代表 Windows / ANSYS 实机验收。流场均匀性也不能直接代替成膜均匀性证据。

</details>

---

<div align="center">

<sub>MF &nbsp;·&nbsp; Mesh precision. Flow intelligence.</sub>

</div>
