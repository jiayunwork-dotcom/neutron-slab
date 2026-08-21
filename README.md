# neutron-slab

neutron-slab 是单群中子扩散的平板临界核算命令行工具：给定扩散系数 D、吸收截面 Σa、裂变产生截面 νΣf 与板厚 t，解出材料曲率 B_m²、几何曲率 B_g²、无限介质增殖 k_inf、有限板有效增殖 k_eff，并判定次临界 / 临界 / 超临界。

- 输入：JSON（`diffusion_coefficient_cm`、`sigma_a_per_cm`、`nu_sigma_f_per_cm`、`thickness_cm`），示例见 `example/bare-slab.json`
- 输出：`keff` 打印 k_inf、k_eff、B_g²、B_m² 与判定（可加 `-json`）；`flux` 打印通量基模；`eigen` 打印差分特征值解并与解析 k_eff 对照；`verify` 核对交叉规则
- 边界：一维裸板，对称取 −t/2 ≤ x ≤ t/2，零通量边界 φ(±t/2)=0；不做燃耗、控制棒、三维、应急疏散图
- 非法参数（D≤0、Σa≤0、νΣf<0、厚度≤0、NaN/Inf）一律以 error 返回；CLI 打印 stderr 并非零退出

## 钉死的约定

- **边界条件**：零通量 φ(±t/2)=0，不采用真空外推距离（外推距离恒为 0，几何曲率只由厚度决定）。
- **单位**：D 与厚度用 cm；Σa、νΣf 用宏观截面 1/cm；微观截面（barn）换算钉死在 `internal/units`：1 barn = 1e-24 cm²，宏观截面 Σ = N [1/cm³] · σ [barn] · 1e-24。
- **公式**（全部在同一 cm/1-cm 单位制下）：
  - L² = D / Σa（cm²）
  - k_inf = νΣf / Σa
  - B_m² = (νΣf − Σa) / D
  - B_g² = (π/t)²（零通量平板 −t/2<x<t/2 基模）
  - k_eff = k_inf / (1 + L²·B_g²)
  - 判定：k_eff 与 1 之差 ≤1e-4（`CriticalityTolerance`）为临界
- **交叉规则**：B_m²=B_g² 时 k_eff→1（曲率判据与 k_eff 判据在临界面一致）；只增厚 B_g 下降、k_eff 上升（k_inf>1 时）；D 增大则泄漏增强、同厚度 k_eff 下降；通量基模中心最大、边界近零、恒非负。
- **差分对照**：`eigen` 用均匀网格中心差分把 `−Dφ'' + Σaφ = (1/k)νΣfφ` 当特征值问题解（零通量边界、Thomas 求解、反幂法），细网格下逼近解析 k_eff；Richarson 外推给出更高阶估计。

## 算例

`example/bare-slab.json`：D=3 cm、Σa=0.0224 1/cm、νΣf=0.0252 1/cm、t=15 cm。

- k_inf = 0.0252/0.0224 = 1.125 > 1（材料本身可超临界）
- t=15 cm：B_g²=0.04386 1/cm²、k_eff≈0.1636 < 1（薄板次临界）
- 临界厚度 t_c = π/√B_m² = π/√0.000933 ≈ 102.8 cm
- t=120 cm：B_g²=0.000685、k_eff≈1.030 > 1（加厚过临界）

## 可测契约

- B_m=B_g 时 k_eff≈1：`core.TestCurvatureBalanceYieldsCritical`
- 加厚 k_eff 上升、薄板次临界厚板超临界：`core.TestThickerSlabIncreasesKeff`
- D 增大 k_eff 下降（泄漏项 L²=D/Σa 方向正确）：`core.TestLargerDiffusionDecreasesKeff`
- 差分特征值在细网格逼近解析 k_eff：`numeric.TestDiffusionEigenMatchesAnalytic`、`numeric.TestGridRefinementConverges`
- 通量基模中心最大、边界近零、非负：`core.TestZeroFluxProfileIsBounded`、`numeric.TestFluxVectorNonNegative`
- 非法输入拒绝：`engine.TestRejectsZeroDiffusionCoefficient` 等 4 个；单位换算钉死：`units.TestBarnToCm2Conversion` 等

## 构建 / 运行 / 测试

```text
go build ./...                     # 编译（纯标准库）
go test ./...                      # 全部测试（units / core / numeric / engine）
go run . keff example/bare-slab.json
go run . keff -json example/bare-slab.json
go run . flux -points 21 example/bare-slab.json
go run . eigen -cells 800 example/bare-slab.json
go run . verify example/bare-slab.json
```
