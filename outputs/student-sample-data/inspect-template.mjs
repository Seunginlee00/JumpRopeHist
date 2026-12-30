import fs from 'node:fs/promises'
import { FileBlob, SpreadsheetFile } from '@oai/artifact-tool'

const inputPath = 'C:/Users/RnD1/Downloads/student_template.xlsx'
const workbook = await SpreadsheetFile.importXlsx(await FileBlob.load(inputPath))
const summary = await workbook.inspect({
  kind: 'workbook,sheet,table,computedStyle',
  maxChars: 6000,
  tableMaxRows: 8,
  tableMaxCols: 8,
})
console.log(summary.ndjson)

const preview = await workbook.render({
  sheetName: '학생목록',
  range: 'A1:G10',
  scale: 2,
  format: 'png',
})
await fs.writeFile(
  'D:/sources/JumpRopeHist/outputs/student-sample-data/template-preview.png',
  new Uint8Array(await preview.arrayBuffer()),
)
