import fs from 'node:fs/promises'
import { FileBlob, SpreadsheetFile } from '@oai/artifact-tool'

const inputPath = 'C:/Users/RnD1/Downloads/student_template.xlsx'
const outputPath = 'D:/sources/JumpRopeHist/outputs/student-sample-data/student_sample_30.xlsx'

const students = [
  ['김민준', '남', 1, '010-2000-0001', '김민수', '010-3000-0001', '부(父)'],
  ['이서연', '여', 2, '010-2000-0002', '이은정', '010-3000-0002', '모(母)'],
  ['박지훈', '남', 3, '010-2000-0003', '박성호', '010-3000-0003', '부(父)'],
  ['최서윤', '여', 4, '010-2000-0004', '최미경', '010-3000-0004', '모(母)'],
  ['정현우', '남', 5, '010-2000-0005', '정영수', '010-3000-0005', '부(父)'],
  ['강민서', '여', 6, '010-2000-0006', '강수진', '010-3000-0006', '모(母)'],
  ['조도윤', '남', 7, '010-2000-0007', '조태식', '010-3000-0007', '부(父)'],
  ['윤지아', '여', 8, '010-2000-0008', '윤하늘', '010-3000-0008', '모(母)'],
  ['장우진', '남', 9, '010-2000-0009', '장민석', '010-3000-0009', '부(父)'],
  ['임하은', '여', 10, '010-2000-0010', '임수연', '010-3000-0010', '모(母)'],
  ['한지후', '남', 11, '010-2000-0011', '한준호', '010-3000-0011', '부(父)'],
  ['오예은', '여', 12, '010-2000-0012', '오지영', '010-3000-0012', '모(母)'],
  ['서준혁', '남', 13, '010-2000-0013', '서동현', '010-3000-0013', '부(父)'],
  ['신채원', '여', 14, '010-2000-0014', '신미정', '010-3000-0014', '모(母)'],
  ['권도현', '남', 15, '010-2000-0015', '권재훈', '010-3000-0015', '부(父)'],
  ['황유진', '여', 16, '010-2000-0016', '황서연', '010-3000-0016', '모(母)'],
  ['안시우', '남', 17, '010-2000-0017', '안성민', '010-3000-0017', '부(父)'],
  ['송하린', '여', 18, '010-2000-0018', '송지혜', '010-3000-0018', '모(母)'],
  ['류건우', '남', 19, '010-2000-0019', '류진호', '010-3000-0019', '부(父)'],
  ['배서아', '여', 20, '010-2000-0020', '배은주', '010-3000-0020', '모(母)'],
  ['백준서', '남', 21, '010-2000-0021', '백경수', '010-3000-0021', '부(父)'],
  ['남다은', '여', 22, '010-2000-0022', '남현숙', '010-3000-0022', '모(母)'],
  ['노태윤', '남', 23, '010-2000-0023', '노준석', '010-3000-0023', '부(父)'],
  ['문서진', '여', 24, '010-2000-0024', '문유리', '010-3000-0024', '모(母)'],
  ['양준호', '남', 25, '010-2000-0025', '양승철', '010-3000-0025', '부(父)'],
  ['유나경', '여', 26, '010-2000-0026', '유정아', '010-3000-0026', '모(母)'],
  ['이도현', '남', 27, '010-2000-0027', '이상훈', '010-3000-0027', '부(父)'],
  ['전민아', '여', 28, '010-2000-0028', '전지은', '010-3000-0028', '모(母)'],
  ['차승민', '남', 29, '010-2000-0029', '차재욱', '010-3000-0029', '부(父)'],
  ['표지안', '여', 30, '010-2000-0030', '표수빈', '010-3000-0030', '모(母)'],
]

const workbook = await SpreadsheetFile.importXlsx(await FileBlob.load(inputPath))
const sheet = workbook.worksheets.getItem('학생목록')

sheet.getRange('A2:G31').values = students
sheet.getRange('A2:A31').format.horizontalAlignment = 'left'
sheet.getRange('B2:C31').format.horizontalAlignment = 'center'
sheet.getRange('D2:G31').format.horizontalAlignment = 'left'
sheet.getRange('A1:G31').format.borders = { preset: 'outside', style: 'thin', color: '#D9D9D9' }
sheet.getRange('A1:G31').format.rowHeight = 22
sheet.freezePanes.freezeRows(1)

await fs.mkdir('D:/sources/JumpRopeHist/outputs/student-sample-data', { recursive: true })
const output = await SpreadsheetFile.exportXlsx(workbook)
await output.save(outputPath)

const inspection = await workbook.inspect({
  kind: 'table',
  range: '학생목록!A1:G31',
  include: 'values',
  tableMaxRows: 32,
  tableMaxCols: 7,
})
console.log(inspection.ndjson)

const preview = await workbook.render({
  sheetName: '학생목록',
  range: 'A1:G12',
  scale: 2,
  format: 'png',
})
await fs.writeFile(
  'D:/sources/JumpRopeHist/outputs/student-sample-data/student-sample-preview.png',
  new Uint8Array(await preview.arrayBuffer()),
)
