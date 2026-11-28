package main

const viewerHTML = `<!doctype html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>SSR 回退范围可视化</title>
<style>
  :root { --bg:#12151b; --panel:#1b2029; --line:#2a313d; --fg:#e9edf2; --muted:#9aa4b2; --accent:#ff9f1c; }
  * { box-sizing: border-box; }
  body { margin:0; font:14px/1.5 system-ui, "PingFang SC", "Microsoft YaHei", sans-serif; background:var(--bg); color:var(--fg); }
  header { padding:18px 24px; border-bottom:1px solid var(--line); }
  h1 { margin:0 0 4px; font-size:18px; }
  p { margin:4px 0; color:var(--muted); }
  .tabs { display:flex; gap:8px; padding:14px 24px 0; flex-wrap:wrap; }
  .tab { padding:8px 14px; border:1px solid var(--line); border-bottom:none; border-radius:8px 8px 0 0; background:var(--panel); cursor:pointer; color:var(--muted); }
  .tab.active { color:var(--fg); border-color:var(--accent); }
  main { padding:0 24px 32px; }
  .panel { display:none; background:var(--panel); border:1px solid var(--line); border-radius:0 8px 8px 8px; padding:16px; }
  .panel.active { display:block; }
  img { max-width:100%; border-radius:6px; display:block; }
  .grid { display:grid; grid-template-columns:repeat(auto-fit,minmax(320px,1fr)); gap:14px; }
  .card { background:#141820; border:1px solid var(--line); border-radius:8px; padding:10px; }
  .card h3 { margin:0 0 8px; font-size:13px; color:var(--muted); font-weight:600; }
  .legend { display:flex; gap:16px; flex-wrap:wrap; margin:12px 0 4px; font-size:12px; color:var(--muted); }
  .sw { display:inline-block; width:12px; height:12px; border-radius:3px; margin-right:6px; vertical-align:-1px; }
  table { border-collapse:collapse; width:100%; font-size:12px; margin-top:12px; }
  th, td { border:1px solid var(--line); padding:6px 8px; text-align:right; }
  th:first-child, td:first-child { text-align:left; }
  .toggle { display:inline-flex; align-items:center; gap:8px; margin:10px 0; cursor:pointer; }
  .note { background:#141820; border-left:3px solid var(--accent); padding:10px 14px; border-radius:0 6px 6px 0; }
  code { color:#ffd28a; }
</style>
</head>
<body>
<header>
  <h1>屏幕空间反射（SSR）回退范围可视化</h1>
  <p>纯 Go 软件渲染，无图形 SDK。光线步进 + 厚度判断 + 四分量彩色置信度；出屏与厚度拒绝回退到程序化环境光。</p>
</header>
<div class="tabs" id="tabs"></div>
<main id="main"></main>
<script>
const frames = 8;
const tabs = [
  ["hero", "主视图"], ["views", "四大视图"], ["compare", "SSR 开关对比"],
  ["sequence", "相机动线序列"], ["stats", "回退统计"], ["about", "方法说明"],
];
const main = document.getElementById("main");
const tabBar = document.getElementById("tabs");
tabs.forEach(([id, label], idx) => {
  const b = document.createElement("button");
  b.className = "tab" + (idx === 0 ? " active" : "");
  b.textContent = label;
  b.onclick = () => {
    document.querySelectorAll(".tab").forEach(t => t.classList.remove("active"));
    b.classList.add("active");
    document.querySelectorAll(".panel").forEach(p => p.classList.remove("active"));
    document.getElementById("panel-" + id).classList.add("active");
  };
  tabBar.appendChild(b);
});
function panel(id, inner) {
  const d = document.createElement("section");
  d.className = "panel" + (main.children.length === 0 ? " active" : "");
  d.id = "panel-" + id;
  d.innerHTML = inner;
  main.appendChild(d);
}
const legend = '<div class="legend">'
  + '<span><i class="sw" style="background:#1ab2a5"></i>SSR 命中</span>'
  + '<span><i class="sw" style="background:#ff9f1c"></i>出屏回退</span>'
  + '<span><i class="sw" style="background:#ef476f"></i>厚度拒绝</span>'
  + '<span><i class="sw" style="background:#fff05a"></i>厚度守卫标记</span>'
  + '<span><i class="sw" style="background:#785cc8"></i>步数预算耗尽</span>'
  + '<span><i class="sw" style="background:#5e7280"></i>相机背面</span>'
  + '</div>';
panel("hero", '<div class="note">橙色斜纹区域即反射回退到环境光的范围；黄色点为厚度守卫拒绝，防止反射吸附到错误前景。</div>'
  + legend + '<img src="ssr_composite.png" alt="composite">');
panel("views", '<div class="grid">'
  + card("最终合成（含回退范围叠加）", "ssr_composite.png")
  + card("反射图 Reflection Buffer", "ssr_reflection.png")
  + card("回退掩码 Fallback Mask", "ssr_mask.png")
  + card("彩色置信度 Confidence", "ssr_confidence.png") + "</div>" + legend);
panel("compare", '<div class="note">关闭屏反后，所有反射均来自程序化环境（<code>SampleEnvironment</code>），不读取任何屏幕空间数据，环境反射仍然正确。</div>'
  + '<img src="ssr_compare.png">');
let seq = '<div class="grid">';
for (let k = 0; k < frames; k++) {
  const n = String(k).padStart(2, "0");
  seq += card("帧 " + k + " 合成", "seq/frame_" + n + "_composite.png")
       + card("帧 " + k + " 回退掩码", "seq/frame_" + n + "_mask.png");
}
seq += '</div><h3>序列动画</h3><img src="seq/composite.gif" style="max-width:520px">';
seq += '<h3>相机动线顶视图</h3><img src="camera_path.png">';
panel("sequence", seq);
panel("stats", '<p>每帧机器可读统计见 <code>artifacts/summary.json</code>。</p><div id="table"></div>');
panel("about", '<div class="note">'
  + '<p><b>步进：</b>反射射线在视图空间按固定步长行进，逐步投影到 G-Buffer，相邻步深度差（gap）符号变化判定穿越，再做 6 次二分细化。</p>'
  + '<p><b>厚度判断：</b>仅当穿越 gap 小于厚度阈值（默认 0.28 视图单位）才接受命中；gap 过大判定为错误前景并回退，掩码中红色 + 黄点标记。</p>'
  + '<p><b>置信度：</b>边缘衰减 × 距离衰减 × 掠射角 × 厚度贴合 四分量相乘，热力图蓝→红展示。</p>'
  + '<p><b>环境回退：</b>程序化环境函数提供天空渐变、暖色主光与冷色补光；SSR 关闭时反射项完全使用该函数。</p>'
  + '</div>');
function card(title, src) {
  return '<div class="card"><h3>' + title + '</h3><img src="' + src + '"></div>';
}
fetch("summary.json").then(r => r.json()).then(s => {
  let html = "<table><tr><th>帧</th><th>反射像素</th><th>SSR 命中</th><th>出屏</th><th>厚度拒绝</th><th>步数耗尽</th><th>命中率</th><th>平均置信度</th></tr>";
  s.sequence.forEach(r => {
    html += "<tr><td>" + r.frame + "</td><td>" + r.totalReflective + "</td><td>" + r.ssrHit
      + "</td><td>" + r.offScreen + "</td><td>" + r.thicknessGuard + "</td><td>" + r.rayBudget
      + "</td><td>" + (r.hitRatio * 100).toFixed(1) + "%</td><td>" + r.meanConfidence.toFixed(3) + "</td></tr>";
  });
  html += "</table>";
  document.getElementById("table").innerHTML = html;
}).catch(() => {});
</script>
</body>
</html>`
