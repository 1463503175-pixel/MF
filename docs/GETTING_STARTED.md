# MF v1.0.0 · 快速开始

## 01 / 安装

下载 [完整 Windows 发布包](https://github.com/1463503175-pixel/MF/releases/download/v1.0.0/MF-Windows-x64.zip)，完整解压。

```text
MF.exe
fluent/
  worker/
  runtime/
  templates/
  assets/
  bundle_manifest.json
```

保留上述相对目录。MF 不是单文件程序，不能只下载 EXE。Fluent 离线分析使用随包 Python 运行环境；网格控制及原生 Case 设置导出仍依赖本机相应的 ANSYS 安装。

## 02 / 网格诊断与局部优化

在 ANSYS Workbench 2024 R2 中打开已有目标工程和 Meshing 编辑器。

1. 在连接工程中连接 Workbench，核对目标网格系统。
2. 扫描几何与质量，筛选异常单元，查看局部细化候选。
3. 配置命名组尺寸及启用状态；全局 ElementSize 独立应用。
4. 审核并明确发布命名 Sizing。是否重新划分网格由用户决定。
5. 重新读取质量快照，对比前后变化。

## 03 / Fluent 保存解分析

1. 在「仿真分析」中选择 .cas.h5 或 .dat.h5。
2. 点击「开始分析」，观察进度。
3. 完成后打开报告，查看流量、压力、通道和挡板分布等可取得的结果。
4. 历史记录可重新打开报告；比较时需核对工况、截面与分区。
5. 可以使用输出目录设置、报告另存为及分析日志。

「从 Case 导出 .set」使用独立 Fluent 会话执行原生设置导出和回读，不从 H5 数据伪造设置文件。此操作需要本机 Fluent 可用，不等同于完整物理工况验证。

## 04 / 源码与运行文件

- [桌面源码与测试](../source/)
- [Fluent Worker](../fluent/worker/)
- [报告模板](../fluent/templates/report_v11/)
- [文件校验](../SHA256SUMS.txt) · [发布核验说明](RELEASE.md)

源码为本次上传的独立源码目录，未经发布 EXE 可重建性认证。原有构建脚本沿用 AutoMesh 文件名；如需开发构建，应明确指定 MF.exe 的输出名称，不覆盖官方发布文件。

本轮仅做发布包同步及静态核验，没有运行 ANSYS 或修改任何仿真工程。

---

## MF Engineering Suite

[AutoMesh · 网格诊断](https://github.com/1463503175-pixel/AutoMesh) · [AutoFluent · 流场分析](https://github.com/1463503175-pixel/AutoFluent) · [MF · 一体化工作台](https://github.com/1463503175-pixel/MF)

三个产品独立发布，版本号、安装包和运行依赖不可混用。
