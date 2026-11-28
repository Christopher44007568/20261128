package main

const readmeMarkdown = `# SSR 渲染产物

由 cmd/ssr 纯 Go 生成（仅标准库，无图形 SDK）。

## 主视图（hero 帧，880x550）
- ssr_composite.png  最终合成，斜纹叠加明确标注环境回退范围
- ssr_reflection.png 屏幕空间反射图（回退像素显示环境颜色）
- ssr_mask.png       彩色回退掩码，含厚度守卫黄色标记
- ssr_confidence.png 四分量置信度热力图
- ssr_env_only.png   关闭屏反后的纯环境反射结果
- ssr_compare.png    SSR 开 / 关上下对比
- camera_path.png    相机动线顶视图

## 相机序列（seq/，640x400，共 8 帧）
- frame_00..07_composite.png   带回退范围叠加的合成帧
- frame_00..07_mask.png        每帧回退掩码
- frame_00..07_reflection.png  每帧反射图
- frame_00..07_confidence.png  每帧置信度
- composite.gif                合成帧动画
- summary.json                 每帧回退分类与置信度统计

## 查看
用浏览器打开 index.html，或在 artifacts 目录执行:
  python3 -m http.server 8000
`
