// A drawing of the product for the sign-in page. One SVG so it scales as a
// whole; colours come from design tokens and every value is made-up sample data.

const NAV = ["Overview", "Properties", "Rooms", "Chatbot", "Settings"];
const MONTHS = ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul"];

const TONE = {
  free: { box: "fill-success", text: "fill-success-foreground" },
  taken: { box: "fill-secondary", text: "fill-secondary-foreground" },
  held: { box: "fill-highlight", text: "fill-highlight-foreground" },
};

const ROOMS = [
  { name: "ห้อง 101", type: "สตูดิโอ", price: "฿6,500", status: "ว่าง", tone: TONE.free },
  { name: "ห้อง 102", type: "1 ห้องนอน", price: "฿8,900", status: "มีผู้เช่า", tone: TONE.taken },
  { name: "ห้อง 203", type: "1 ห้องนอน", price: "฿9,200", status: "จองแล้ว", tone: TONE.held },
  { name: "ห้อง 305", type: "2 ห้องนอน", price: "฿14,000", status: "ว่าง", tone: TONE.free },
];

const MESSAGES = [
  { who: "ก", text: "มีห้องว่างไหมคะ", time: "12:08" },
  { who: "น", text: "ค่าเช่าเท่าไรครับ", time: "11:42" },
  { who: "ม", text: "ขอนัดดูห้องค่ะ", time: "09:15" },
  { who: "ต", text: "เลี้ยงแมวได้ไหม", time: "08:30" },
];

export function DashboardArt({ className }: { className?: string }) {
  return (
    <svg viewBox="-16 60 740 550" aria-hidden className={className}>
      {/* app window */}
      <g className="drop-shadow-xl">
        <rect x="60" y="77" width="644" height="458" rx="24" className="fill-card" />
      </g>

      {/* sidebar */}
      <line x1="180" y1="77" x2="180" y2="535" className="stroke-border" />
      <text x="76" y="107" fontSize="14" className="fill-primary font-bold">Rentique</text>
      <rect x="70" y="128" width="100" height="26" rx="13" className="fill-secondary" />
      {NAV.map((item, i) => (
        <g key={item} className={i === 0 ? "fill-secondary-foreground" : "fill-muted-foreground"}>
          <rect x="80" y={136 + i * 32} width="10" height="10" rx="3" />
          <text x="98" y={145 + i * 32} fontSize="10" className="font-semibold">{item}</text>
        </g>
      ))}

      {/* search */}
      <rect x="196" y="92" width="170" height="22" rx="11" className="fill-muted" />
      <circle cx="209" cy="102" r="4" fill="none" className="stroke-muted-foreground" />
      <text x="221" y="106" fontSize="9" className="fill-muted-foreground">Search rooms</text>

      {/* summary */}
      {[
        { x: 196, label: "Available rooms", value: "12", delta: "3 new this week" },
        { x: 370, label: "Occupancy", value: "86%", delta: "+4% this month" },
      ].map((card) => (
        <g key={card.label}>
          <rect x={card.x} y="126" width="164" height="58" rx="12" fill="none" className="stroke-border" />
          <text x={card.x + 12} y="143" fontSize="9" className="fill-muted-foreground">{card.label}</text>
          <text x={card.x + 12} y="168" fontSize="20" className="fill-foreground font-bold">{card.value}</text>
          <text x={card.x + 152} y="167" fontSize="8" textAnchor="end" className="fill-success-foreground">{card.delta}</text>
        </g>
      ))}

      {/* chart */}
      <text x="196" y="204" fontSize="9" className="fill-muted-foreground">Monthly revenue</text>
      <text x="196" y="222" fontSize="15" className="fill-foreground font-bold">฿284,500</text>
      {[240, 268, 296, 324].map((y) => (
        <line key={y} x1="196" y1={y} x2="534" y2={y} className="stroke-muted" />
      ))}
      <path
        d="M202 298 C220 258 242 250 262 276 S298 336 324 312 S350 268 372 288 S398 316 420 276 S452 246 474 292 S506 322 528 244"
        fill="none"
        strokeWidth="2.5"
        strokeLinecap="round"
        className="stroke-primary"
      />
      <circle cx="420" cy="276" r="4" strokeWidth="2.5" className="fill-card stroke-primary" />
      <rect x="394" y="247" width="52" height="19" rx="6" className="fill-foreground" />
      <text x="420" y="260" fontSize="9" textAnchor="middle" className="fill-background font-semibold">฿46,200</text>
      {MONTHS.map((month, i) => (
        <text key={month} x={208 + i * 52} y="345" fontSize="8" textAnchor="middle" className="fill-muted-foreground">{month}</text>
      ))}

      {/* rooms table */}
      <line x1="196" y1="358" x2="534" y2="358" className="stroke-border" />
      <text x="196" y="377" fontSize="10" className="fill-foreground font-semibold">Rooms</text>
      <text x="534" y="377" fontSize="9" textAnchor="end" className="fill-primary font-semibold">View all</text>
      {ROOMS.map((room, i) => {
        const y = 388 + i * 34;
        return (
          <g key={room.name}>
            <rect x="196" y={y} width="338" height="28" rx="8" className="fill-surface" />
            <text x="262" y={y + 18} fontSize="10" textAnchor="end" className="fill-foreground font-semibold">{room.name}</text>
            <text x="286" y={y + 18} fontSize="9" className="fill-muted-foreground">{room.type}</text>
            <text x="440" y={y + 18} fontSize="10" textAnchor="end" className="fill-foreground">{room.price}</text>
            <rect x="466" y={y + 6} width="60" height="16" rx="4" className={room.tone.box} />
            <text x="496" y={y + 17} fontSize="8" textAnchor="middle" className={`${room.tone.text} font-semibold`}>{room.status}</text>
          </g>
        );
      })}

      {/* profile column */}
      <line x1="550" y1="77" x2="550" y2="535" className="stroke-border" />
      <circle cx="627" cy="164" r="27" className="fill-secondary" />
      <text x="627" y="170" fontSize="16" textAnchor="middle" className="fill-secondary-foreground font-bold">ส</text>
      <text x="627" y="212" fontSize="13" textAnchor="middle" className="fill-foreground font-semibold">สมชาย ใจดี</text>
      <text x="627" y="227" fontSize="8" textAnchor="middle" className="fill-muted-foreground">somchai@example.com</text>
      <text x="627" y="257" fontSize="9" textAnchor="middle" className="fill-muted-foreground">Total rooms</text>
      <text x="627" y="280" fontSize="20" textAnchor="middle" className="fill-foreground font-bold">48</text>
      <rect x="589" y="291" width="76" height="24" rx="12" className="fill-primary" />
      <text x="627" y="307" fontSize="9" textAnchor="middle" className="fill-primary-foreground font-semibold">+ Add room</text>
      <text x="566" y="346" fontSize="10" className="fill-foreground font-semibold">LINE messages</text>
      {MESSAGES.map((message, i) => {
        const y = 360 + i * 38;
        return (
          <g key={message.time}>
            <circle cx="576" cy={y + 12} r="10" className="fill-muted" />
            <text x="576" y={y + 16} fontSize="9" textAnchor="middle" className="fill-foreground">{message.who}</text>
            <text x="593" y={y + 11} fontSize="9" className="fill-foreground font-semibold">{message.text}</text>
            <text x="593" y={y + 23} fontSize="8" className="fill-muted-foreground">{message.time}</text>
          </g>
        );
      })}

      {/* floating chat card */}
      <g className="drop-shadow-xl">
        <rect x="0" y="390" width="200" height="200" rx="20" className="fill-card" />
      </g>
      <circle cx="30" cy="422" r="15" className="fill-success" />
      <path d="M23 422 l5 5 l9 -10" fill="none" strokeWidth="2.5" strokeLinecap="round" className="stroke-success-foreground" />
      <text x="54" y="420" fontSize="13" className="fill-foreground font-bold">LINE chat</text>
      <text x="54" y="434" fontSize="9" className="fill-muted-foreground">Auto reply is on</text>
      <rect x="16" y="454" width="124" height="28" rx="12" className="fill-muted" />
      <text x="28" y="472" fontSize="11" className="fill-foreground">มีห้องว่างไหมคะ</text>
      <rect x="58" y="490" width="126" height="28" rx="12" className="fill-primary" />
      <text x="121" y="508" fontSize="11" textAnchor="middle" className="fill-primary-foreground">ว่าง 12 ห้องค่ะ</text>
      <line x1="16" y1="538" x2="184" y2="538" className="stroke-border" />
      <text x="16" y="566" fontSize="19" className="fill-foreground font-bold">12 ห้อง</text>
      <text x="184" y="565" fontSize="10" textAnchor="end" className="fill-success-foreground font-semibold">ว่างวันนี้</text>
    </svg>
  );
}
