<div align="center">

<img src="source/assets/MF.png" width="112" alt="MF">

<h1>MF · 网格与仿真工作台</h1>

<p><strong>从网格质量到仿真结果，让每一轮修改都有对照。</strong></p>

<p>为使用 ANSYS Workbench、Meshing 和 Fluent 的工程师打造。<br>
在划分网格时定位缺陷，在求解完成后读懂流量和压降。</p>

<a href="https://github.com/1463503175-pixel/MF/releases/tag/v1.0.0"><img src="https://img.shields.io/badge/Download-Windows%20x64-1468B3?style=for-the-badge&amp;logo=windows&amp;logoColor=white" alt="下载 Windows 版"></a>
<a href="docs/GETTING_STARTED.md"><img src="https://img.shields.io/badge/Guide-Quick%20start-24292F?style=for-the-badge" alt="快速开始"></a>

<sub>ANSYS Workbench 2024 R2 &nbsp;·&nbsp; Windows x64 &nbsp;·&nbsp; Fluent HDF5</sub>

</div>

---

## 从工程问题出发

对于批量式 ALD 反应腔这样的复杂算例，网格和流场各有一组问题。网格阶段要找出质量异常集中在哪里、哪些面值得细化。求解完成后，要看各排孔如何分配流量、压降集中在哪一段，以及改版后这些结果有没有变化。MF 把这两组工作放进同一个桌面应用。

```mermaid
flowchart LR
    subgraph Mesh["网格质量"]
        A["Workbench 工程"] --> B["质量诊断"]
        B --> C["审核局部细化"]
        C --> D["对比质量快照"]
    end
    subgraph Fluent["仿真结果"]
        E["Fluent H5 保存解"] --> F["生成分析报告"]
        F --> G["定位流量与压降异常"]
        G --> H["比较历史工况"]
    end
    style A fill:#eaf4ff,stroke:#4485bc,color:#153b5c
    style D fill:#eaf4ff,stroke:#4485bc,color:#153b5c
    style E fill:#e7f6f3,stroke:#2d8c80,color:#164742
    style H fill:#e7f6f3,stroke:#2d8c80,color:#164742
```

## 网格质量 · 找到值得细化的位置

连接 Workbench 中的目标工程，从 Meshing 读取网格质量。根据质量规则标记异常单元，查看局部方案影响的区域，再按命名组设置目标尺寸并审核发布。

- **诊断当前网格** 查看质量指标、异常单元和局部优化候选。
- **控制细化范围** 在命名组层面调整尺寸，审核后写入 Meshing。
- **检查前后变化** 对比两轮质量快照，查看质量分布和历史趋势。

## 仿真分析 · 看清流量怎么分

选择 Fluent H5 保存解，生成可交互的分析报告。可以从全腔流路和压降切入，再下钻到片间通道和挡板孔位，查看流量偏低的位置。

- **看整腔** 查看流路、气相组分、片间流量与压力分布。
- **看单孔** 按孔排筛选挡板孔位，点选查看坐标、净流量和相对整板平均值。
- **看改版** 从历史记录打开报告，比较不同工况或设计版本的分析结果。

## 开始使用

在 [v1.0.0 发布页](https://github.com/1463503175-pixel/MF/releases/tag/v1.0.0) 下载 `MF-Windows-x64.zip`。解压后运行 `MF.exe`，将随包的 `fluent/` 目录与程序放在同一层。

[快速开始](docs/GETTING_STARTED.md) · [桌面程序源码](source/) · [分析引擎与报告模板](fluent/) · [提交问题](https://github.com/1463503175-pixel/MF/issues)
