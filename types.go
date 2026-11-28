package main

// 几何基准（单位：米）
const (
	gridUnit = 0.30 // 基础网格模数
	bayW     = 1.50 // 标准开间宽度 = 5 个网格
	floorH   = 3.00 // 层高
	slabT    = 0.22 // 楼板厚度
	halfH    = floorH / 2

	fontTitle = 18.0
	fontLabel = 12.0
	fontSmall = 10.0
)

// Kind 模块类型
type Kind int

const (
	KindSolid  Kind = iota // 实心墙板
	KindWindow             // 带窗模块
	KindCorner             // 转角实体模块
)

// Rect 平面矩形（x 沿墙长方向，z 为高程方向）
type Rect struct {
	X1, Z1, X2, Z2 float64
}

// Module 已就位的立面模块
type Module struct {
	ID      string
	Wall    string // front / side
	Bay     int    // 开间序号，0 为转角开间
	Row     int    // 半层行序号（每层两行）
	Origin  float64
	Z       float64
	W, H    float64
	Kind    Kind
	Sig     string // 重复规则使用的型号签名
	Windows []Rect // 绝对坐标窗洞
}

// Transition 相邻模块高低差过渡件
type Transition struct {
	ID    string
	Wall  string
	SeamX float64 // 接缝沿墙位置
	Z     float64 // 过渡件高程
	Note  string
}

// Wall 一面墙的拼装结果
type Wall struct {
	Name        string
	Label       string
	Bays        int
	Modules     []*Module
	Transitions []Transition
	Rejections  int // 重复规则拒绝次数
	Fallbacks   int // 规则兜底次数
}

// Building 整栋 L 形建筑
type Building struct {
	Floors    int
	Front     *Wall
	Side      *Wall
	Seed      int64
	TotalH    float64
	SlabBands []Rect
}
