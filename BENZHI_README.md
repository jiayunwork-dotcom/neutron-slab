# neutron-slab

neutron-slab 是单群中子扩散的平板临界核算命令行工具：给定扩散系数 D、吸收截面 Σa、裂变产生截面 νΣf 与板厚 t，解出材料曲率 B_m²、几何曲率 B_g²、无限介质增殖 k_inf、有限板有效增殖 k_eff，并判定次临界 / 临界 / 超临界。

## 构建 / 运行 / 测试

```text
go build ./...     # 编译
go run . keff example/bare-slab.json
go test ./...      # 测试
```

## 评测镜像

本目录评测专用文件（勿覆盖项目自带 Dockerfile/README）：

- `benzhi.Dockerfile`
- `build_benzhi_docker.sh`
- `BENZHI_README.md`（本文件）

两种架构都要构建并进容器验证：

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh <image-name> linux/arm64
./build_benzhi_docker.sh <image-name> linux/amd64
docker run -it <image-name>:latest
```
