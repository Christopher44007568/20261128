# 沿射线积分的高度雾

这是一个仅使用 Go 标准库的 CPU 渲染示例。场景包含走廊、砖砌近墙和三盏灯柱；其中一盏灯柱的下半段位于近墙之后，用来检查屏幕空间光晕是否错误穿透墙体。

## 输出

运行后会生成三张同机位、同尺寸的图片：

- `renders/no_fog.png`：关闭大气的清晰表面渲染。
- `renders/layered_fog.png`：两层不同高度尺度的解析高度雾。
- `renders/light_pillars_occluded.png`：加入点光在雾中的散射与墙体遮挡。

![无雾](renders/no_fog.png)
![分层雾](renders/layered_fog.png)
![光柱遮挡](renders/light_pillars_occluded.png)

## 运行

```bash
go run .
```

可调整视口与采样数：

```bash
go run . -width 1280 -height 720 -samples 4 -out renders
```

只依赖 `image/png`、`math`、`flag`、`sync` 等标准库。

## 积分模型

每层雾的密度为：

```text
rho_i(y) = rho0_i * exp(-max(0, y - baseY_i) / H_i)
```

沿射线 `p(t) = origin + dir*t` 的解析光学厚度为：

```text
tau_i(t0,t1) = integral(rho_i(p(t)) dt, t0, t1)
             = (rho_i(y(t0)) - rho_i(y(t1))) * H_i / dir.y   (dir.y != 0)
             = rho_i(y(t0)) * (t1 - t0)                     (dir.y == 0)
```

射线穿过雾层底面时会在交点处分段，避免把底面以下的密度误当成继续指数衰减。总透射率为 `exp(-sum(tau_i))`。

点光散射不是对最终像素叠加光晕，而是沿主射线积分：

```text
L = integral(
      rho(p) * T_camera(p) * T_light(p)
      * I / (4*pi*(distance_to_light^2 + radius^2))
      ds, 0, t_hit)
```

`T_light` 使用从雾中样点到光源的解析光学厚度；每个样点还会对光源做几何可见性测试。这样，穿过近墙的照明路径会被移除，而越过墙顶的真实路径仍会保留。

## 视口与遮挡

- 相机射线由归一化坐标和固定垂直 FOV 生成。输出分辨率只改变每像素采样密度，不使用像素尺寸参与雾的世界距离或密度计算。
- 主射线的积分上限是最近表面交点 `t_hit`；没有交点时才使用最大可视距离。
- 点光散射逐样点测试样点到光源的遮挡，因此砖墙后的下半段灯柱、灯光透射和雾中散射都会被正确截断。

## 验证

```bash
go test ./...
go vet ./...
```

测试覆盖解析积分与高密度数值积分对照、水平射线恒定密度、点光逆平方衰减、同视场缩放下的世界射线不变性，以及近墙对灯柱和雾中光路的遮挡。
