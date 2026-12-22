.pragma library

// Same decimal units as the engine's human(): 1 GB = 1000^3 bytes.
function bytes(b) {
    if (b === undefined || b === null || isNaN(b) || b <= 0)
        return "–"
    if (b < 1000)
        return Math.round(b) + " B"
    const units = ["kB", "MB", "GB", "TB", "PB"]
    let i = -1
    do {
        b /= 1000
        i++
    } while (b >= 1000 && i < units.length - 1)
    return b.toFixed(1) + " " + units[i]
}

function rate(b) {
    return b > 0 ? bytes(b) + "/s" : "0 B/s"
}

function uptime(sec) {
    const d = Math.floor(sec / 86400), h = Math.floor(sec % 86400 / 3600), m = Math.floor(sec % 3600 / 60)
    return d > 0 ? d + "d " + h + "h" : h + "h " + m + "m"
}

function plural(n, word) {
    return n === 1 ? "1 " + word : n + " " + word + "s"
}

// "today", "3 days ago", "5 months ago" for a unix time in seconds; "" when unknown.
function ago(unix) {
    if (!unix)
        return ""
    const d = Math.floor((Date.now() / 1000 - unix) / 86400)
    if (d < 1)
        return "today"
    if (d === 1)
        return "yesterday"
    if (d < 60)
        return d + " days ago"
    if (d < 730)
        return Math.floor(d / 30) + " months ago"
    return Math.floor(d / 365) + " years ago"
}

// 1234567 → "1,234,567"
function count(n) {
    return String(Math.round(n || 0)).replace(/\B(?=(\d{3})+(?!\d))/g, ",")
}

// A file:// URL for a local path; '#', '%' and spaces in names are escaped.
function fileUrl(path) {
    return "file://" + path.split("/").map(encodeURIComponent).join("/")
}

// Same order as groups in engine.go.
const groupOrder = ["System", "Trash", "Browsers", "Apps", "Developer", "Projects", "Installers", "Privacy", "Leftovers"]

function groupRank(g) {
    const i = groupOrder.indexOf(g)
    return i < 0 ? groupOrder.length : i
}

// "A", "A and B", "A, B and C"
function joinAnd(names) {
    return names.length < 2 ? names.join("") : names.slice(0, -1).join(", ") + " and " + names[names.length - 1]
}

// "just now", "4 min ago", "2 h ago" for a time in milliseconds
function minutesAgo(ms, now) {
    const m = Math.floor((now - ms) / 60000)
    return m < 1 ? "just now" : m < 60 ? m + " min ago" : Math.floor(m / 60) + " h ago"
}

// Squarified treemap (Bruls, Huizing, van Wijk). values: positive numbers, largest first.
// Returns one {x, y, w, h, i} per value, tiling the rectangle with areas in proportion.
function squarify(values, x, y, w, h) {
    values = values.map(v => v > 0 ? v : 0)
    const nonzero = values.filter(v => v > 0)
    if (nonzero.length < values.length) { // zero-size entries get no tile; keep indexes pointing at the input
        const idx = []
        values.forEach((v, k) => { if (v > 0) idx.push(k) })
        return squarify(nonzero, x, y, w, h).map(r => Object.assign(r, { i: idx[r.i] }))
    }
    const total = values.reduce((s, v) => s + v, 0)
    if (!(total > 0) || w <= 0 || h <= 0)
        return []
    const areas = values.map(v => v * w * h / total)
    const worst = (row, side) => {
        const s = row.reduce((a, b) => a + b, 0)
        return Math.max(side * side * row[0] / (s * s), s * s / (side * side * row[row.length - 1]))
    }
    const out = []
    let i = 0
    while (i < areas.length) {
        const side = Math.min(w, h)
        let row = [areas[i]]
        let j = i + 1
        while (j < areas.length && worst(row.concat([areas[j]]), side) <= worst(row, side))
            row.push(areas[j++])
        const rowArea = row.reduce((a, b) => a + b, 0)
        if (w >= h) { // a column along the left edge
            const cw = j === areas.length ? w : rowArea / h
            let cy = y
            row.forEach((a, k) => { const rh = a / cw; out.push({ x: x, y: cy, w: cw, h: rh, i: i + k }); cy += rh })
            x += cw; w -= cw
        } else { // a row along the top edge
            const rh = j === areas.length ? h : rowArea / w
            let cx = x
            row.forEach((a, k) => { const rw = a / rh; out.push({ x: cx, y: y, w: rw, h: rh, i: i + k }); cx += rw })
            y += rh; h -= rh
        }
        i = j
    }
    return out
}

// Self-check for squarify: every value gets one rectangle inside the bounds, areas are
// in proportion, and no two rectangles overlap. Returns "" when the layout is sound.
function treemapCheck() {
    const cases = [[100], [5, 3, 2], [60, 25, 10, 3, 1, 1], Array.from({ length: 31 }, (_, k) => 1000 / (k + 1)), [1e12, 1, 1], [100, 0, 0], [7, 0, 3]]
    for (const values of cases) {
        for (const [W, H] of [[800, 400], [300, 600], [1, 1]]) {
            const r = squarify(values, 0, 0, W, H)
            const total = values.reduce((s, v) => s + v, 0)
            if (r.length !== values.filter(v => v > 0).length)
                return "count " + r.length + " for " + values
            if (r.some(a => [a.x, a.y, a.w, a.h].some(isNaN)))
                return "NaN tile for " + values
            for (const a of r) {
                const want = values[a.i] / total * W * H
                if (Math.abs(a.w * a.h - want) > 1e-6 * W * H + 1e-9)
                    return "area off for value " + values[a.i]
                if (a.x < -1e-9 || a.y < -1e-9 || a.x + a.w > W + 1e-6 || a.y + a.h > H + 1e-6)
                    return "outside bounds"
                for (const b of r) {
                    if (a === b) continue
                    const ox = Math.min(a.x + a.w, b.x + b.w) - Math.max(a.x, b.x)
                    const oy = Math.min(a.y + a.h, b.y + b.h) - Math.max(a.y, b.y)
                    if (ox > 1e-6 && oy > 1e-6)
                        return "overlap"
                }
            }
        }
    }
    return ""
}
