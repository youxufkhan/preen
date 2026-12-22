// Runs Format.js self-checks outside Qt: node gui/qml/check.mjs
import { readFileSync } from "node:fs"
const src = readFileSync(new URL("./Format.js", import.meta.url), "utf8").replace(".pragma library", "")
const fail = new Function(src + "\nreturn treemapCheck()")()
if (fail) { console.error("treemap self-check failed:", fail); process.exit(1) }
console.log("treemap self-check ok")
