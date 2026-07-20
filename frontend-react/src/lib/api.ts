import JSEncrypt from 'jsencrypt'
import type {
  ApiResponse,
  ApiUser,
  ClassStatistics,
  ClassRoom,
  JumpRopeType,
  RecordSheet,
  SchoolCandidate,
  SchoolInfo,
  Student,
  StudentStatistics,
  StudentPage,
  User,
} from '../types'
import { expireSession, getSession, type AuthSession } from './session'

const API_BASE_URL =
  import.meta.env.VITE_API_BASE_URL?.replace(/\/$/, '') ??
  'http://127.0.0.1:1010'

export class ApiError extends Error {
  status: number

  constructor(message: string, status: number) {
    super(message)
    this.name = 'ApiError'
    this.status = status
  }
}

async function request<T>(
  path: string,
  options: RequestInit = {},
  authenticated = false,
): Promise<T> {
  const headers = new Headers(options.headers)
  headers.set('Content-Type', 'application/json')

  if (authenticated) {
    const token = getSession()?.token
    if (!token) {
      expireSession()
      throw new ApiError('로그인이 필요합니다.', 401)
    }
    headers.set('Authorization', `Bearer ${token}`)
  }

  let response: Response
  try {
    response = await fetch(`${API_BASE_URL}${path}`, { ...options, headers })
  } catch {
    throw new ApiError(
      '백엔드 서버에 연결할 수 없습니다. 서버 실행 상태와 API 주소를 확인해주세요.',
      0,
    )
  }

  const body = (await response.json().catch(() => null)) as ApiResponse<T> | null
  if (!response.ok || !body?.success) {
    if (response.status === 401 && authenticated) expireSession()
    throw new ApiError(
      body?.error || body?.message || '요청을 처리하지 못했습니다.',
      response.status,
    )
  }

  return body.data as T
}

async function requestForm<T>(path: string, form: FormData): Promise<T> {
  const token = getSession()?.token
  if (!token) {
    expireSession()
    throw new ApiError('로그인이 필요합니다.', 401)
  }
  let response: Response
  try {
    response = await fetch(`${API_BASE_URL}${path}`, {
      method: 'POST',
      body: form,
      headers: { Authorization: `Bearer ${token}` },
    })
  } catch {
    throw new ApiError('백엔드 서버에 연결할 수 없습니다.', 0)
  }
  const body = (await response.json().catch(() => null)) as ApiResponse<T> | null
  if (!response.ok || !body?.success) {
    if (response.status === 401) expireSession()
    throw new ApiError(body?.error || body?.message || '요청을 처리하지 못했습니다.', response.status)
  }
  return body.data as T
}

async function encryptPassword(password: string) {
  const data = await request<{ publicKey: string }>('/api/auth/public-key')
  const encryptor = new JSEncrypt()
  encryptor.setPublicKey(data.publicKey)
  const encrypted = encryptor.encrypt(password)
  if (!encrypted) throw new ApiError('비밀번호 암호화에 실패했습니다.', 0)
  return encrypted
}

function mapUser(user: ApiUser): User {
  return {
    id: user.idx,
    loginId: user.login_id ?? user.loginId ?? '',
    name: user.name,
    email: user.email ?? '',
    role: user.user_role ?? user.userRole ?? 'USER',
  }
}

export async function login(
  loginId: string,
  password: string,
): Promise<AuthSession> {
  const encryptedPassword = await encryptPassword(password)
  const data = await request<{ token: string; user: ApiUser }>(
    '/api/auth/login',
    {
      method: 'POST',
      body: JSON.stringify({ loginId, password: encryptedPassword }),
    },
  )
  return { token: data.token, user: mapUser(data.user) }
}

export async function register(input: {
  loginId: string
  name: string
  userRole: string
  password: string
}) {
  const password = await encryptPassword(input.password)
  return request<{ token: string; user: ApiUser }>('/api/auth/register', {
    method: 'POST',
    body: JSON.stringify({ ...input, password }),
  })
}

export async function changePassword(loginId: string, newPassword: string) {
  const password = await encryptPassword(newPassword)
  return request<null>('/api/auth/change-password', {
    method: 'POST',
    body: JSON.stringify({ loginId, newPassword: password }),
  })
}

type RawSchool = {
  idx: number
  name?: string
  address?: string
  external_provider?: string
  external_school_code?: string
  external_office_code?: string
	  office_name?: string
  school_level?: string
}

function mapSchool(school: RawSchool): SchoolInfo {
  return {
    id: school.idx,
    name: school.name ?? '',
    address: school.address ?? '',
  }
}

export async function getSchools(keyword?: string): Promise<SchoolInfo[]> {
  const query = keyword ? `?keyword=${encodeURIComponent(keyword)}` : ''
  const data = await request<RawSchool[]>(`/api/v1/schools${query}`, {}, true)
  return data.map(mapSchool)
}

export async function getMySchools(): Promise<SchoolInfo[]> {
  const data = await request<RawSchool[]>('/api/v1/my-schools', {}, true)
  return data.map(mapSchool)
}

export async function getSchoolLevelSettings(): Promise<string[]> {
  const data = await request<{ school_levels: string[] }>(
    '/api/v1/settings/school-levels',
    {},
    true,
  )
  return data.school_levels
}

export async function updateSchoolLevelSettings(levels: string[]): Promise<string[]> {
  const data = await request<{ school_levels: string[] }>(
    '/api/v1/settings/school-levels',
    { method: 'PUT', body: JSON.stringify({ school_levels: levels }) },
    true,
  )
  return data.school_levels
}

export async function addMySchool(schoolId: number): Promise<SchoolInfo> {
  const school = await request<RawSchool>(
    '/api/v1/my-schools',
    { method: 'POST', body: JSON.stringify({ school_id: schoolId }) },
    true,
  )
  return mapSchool(school)
}

export async function searchSchools(keyword: string): Promise<SchoolCandidate[]> {
  const data = await request<RawSchool[]>(
    `/api/v1/schools?keyword=${encodeURIComponent(keyword)}`,
    {},
    true,
  )
  return data.map((school) => ({
    id: school.idx,
    provider: school.external_provider ?? '',
    school_code: school.external_school_code ?? '',
    office_code: school.external_office_code ?? '',
    name: school.name ?? '',
    address: school.address ?? '',
    school_level: school.school_level ?? '',
    office_name: school.office_name ?? '',
  }))
}

type RawClass = {
  idx: number
  school_id: number
  class_name?: string
  grade?: number
  year?: string
  semester?: string
  student_count?: number
}

function mapClass(classRoom: RawClass): ClassRoom {
  return {
    id: classRoom.idx,
    schoolId: classRoom.school_id,
    className: classRoom.class_name ?? '',
    grade: classRoom.grade ?? 0,
    year: classRoom.year ?? '',
    semester: classRoom.semester ?? '',
    studentCount: classRoom.student_count ?? 0,
  }
}

export async function getClasses(): Promise<ClassRoom[]> {
  const data = await request<RawClass[]>('/api/v1/classes', {}, true)
  return data.map(mapClass)
}

export async function createClass(input: {
  schoolId: number
  className?: string
  grade: number
  year: string
  semester: string
}): Promise<ClassRoom> {
  const classRoom = await request<RawClass>(
    '/api/v1/classes',
    {
      method: 'POST',
      body: JSON.stringify({
        school_id: input.schoolId,
        ...(input.className ? { class_name: input.className } : {}),
        grade: input.grade,
        year: input.year,
        semester: input.semester,
      }),
    },
    true,
  )
  return mapClass(classRoom)
}

type RawStudent = {
  idx: number
  name: string
  gender?: string
  student_no?: number
  student_phone?: string
  parent_name?: string
  parent_phone?: string
  parent_relationship?: string
}

function mapStudent(student: RawStudent): Student {
  return {
    id: student.idx,
    name: student.name,
    gender: student.gender ?? '',
    studentNo: student.student_no,
    studentPhone: student.student_phone ?? '',
    parentName: student.parent_name ?? '',
    parentPhone: student.parent_phone ?? '',
    parentRelationship: student.parent_relationship ?? '',
  }
}

type RawStudentPage = {
  items: RawStudent[]
  page: number
  page_size: number
  total: number
  total_pages: number
}

export async function getStudents(
  classId: number,
  page = 1,
  pageSize = 10,
): Promise<StudentPage> {
  const data = await request<RawStudentPage>(
    `/api/v1/students?class_id=${classId}&page=${page}&page_size=${pageSize}`,
    {},
    true,
  )
  return {
    items: data.items.map(mapStudent),
    page: data.page,
    pageSize: data.page_size,
    total: data.total,
    totalPages: data.total_pages,
  }
}

type RawJumpRopeType = {
  idx: number
  type_name: string
  type_description?: string
}

type RawRecord = {
  student_info_id: number
  student_id: number
  student_no?: number
  name: string
  is_present: boolean
  type_count?: number
}

type RawRecordSheet = {
  class_id: number
  report_date: string
  jump_rope_type_id: number
  records: RawRecord[]
}

function mapRecordSheet(sheet: RawRecordSheet): RecordSheet {
  return {
    classId: sheet.class_id,
    reportDate: sheet.report_date,
    jumpRopeTypeId: sheet.jump_rope_type_id,
    records: sheet.records.map((record) => ({
      studentInfoId: record.student_info_id,
      studentId: record.student_id,
      studentNo: record.student_no,
      name: record.name,
      isPresent: record.is_present,
      typeCount: record.type_count,
    })),
  }
}

export async function getJumpRopeTypes(): Promise<JumpRopeType[]> {
  const data = await request<RawJumpRopeType[]>('/api/v1/jump-rope-types', {}, true)
  return data.map((type) => ({
    id: type.idx,
    name: type.type_name,
    description: type.type_description ?? '',
  }))
}

export async function getStudentRecordSheet(
  classId: number,
  reportDate: string,
  jumpRopeTypeId: number,
): Promise<RecordSheet> {
  const data = await request<RawRecordSheet>(
    `/api/v1/student-logs?class_id=${classId}&report_date=${reportDate}&jump_rope_type_id=${jumpRopeTypeId}`,
    {},
    true,
  )
  return mapRecordSheet(data)
}

type RawStatisticsStudent = {
  student_info_id: number
  student_no?: number
  name: string
  best_count?: number
  average_count?: number
  latest_count?: number
  change_count?: number
  record_count: number
}

type RawStatisticsTrendPoint = {
  date: string
  average_count: number
  record_count: number
  student_count: number
  type_count?: number
}

type RawClassStatistics = {
  class_id: number
  jump_rope_type_id: number
  start_date: string
  end_date: string
  average_count?: number
  highest_count?: number
  recorded_students: number
  total_students: number
  trend: RawStatisticsTrendPoint[]
  students: RawStatisticsStudent[]
}

type RawStudentStatistics = Omit<RawClassStatistics, 'students' | 'recorded_students' | 'total_students' | 'highest_count'> & {
  student: RawStatisticsStudent
}

function mapStatisticsStudent(student: RawStatisticsStudent) {
  return {
    studentInfoId: student.student_info_id,
    studentNo: student.student_no,
    name: student.name,
    bestCount: student.best_count,
    averageCount: student.average_count,
    latestCount: student.latest_count,
    changeCount: student.change_count,
    recordCount: student.record_count,
  }
}

function mapTrendPoint(point: RawStatisticsTrendPoint) {
  return {
    date: point.date,
    averageCount: point.average_count,
    recordCount: point.record_count,
    studentCount: point.student_count,
    typeCount: point.type_count,
  }
}

function statisticsQuery(input: { classId: number; jumpRopeTypeId: number; startDate: string; endDate: string }) {
  return new URLSearchParams({
    class_id: String(input.classId),
    jump_rope_type_id: String(input.jumpRopeTypeId),
    start_date: input.startDate,
    end_date: input.endDate,
  }).toString()
}

export async function getClassStatistics(input: { classId: number; jumpRopeTypeId: number; startDate: string; endDate: string }): Promise<ClassStatistics> {
  const data = await request<RawClassStatistics>(`/api/v1/statistics/class?${statisticsQuery(input)}`, {}, true)
  return {
    classId: data.class_id,
    jumpRopeTypeId: data.jump_rope_type_id,
    startDate: data.start_date,
    endDate: data.end_date,
    averageCount: data.average_count,
    highestCount: data.highest_count,
    recordedStudents: data.recorded_students,
    totalStudents: data.total_students,
    trend: data.trend.map(mapTrendPoint),
    students: data.students.map(mapStatisticsStudent),
  }
}

export async function getStudentStatistics(input: { classId: number; studentInfoId: number; jumpRopeTypeId: number; startDate: string; endDate: string }): Promise<StudentStatistics> {
  const query = new URLSearchParams(statisticsQuery(input))
  query.set('student_info_id', String(input.studentInfoId))
  const data = await request<RawStudentStatistics>(`/api/v1/statistics/student?${query}`, {}, true)
  return {
    classId: data.class_id,
    jumpRopeTypeId: data.jump_rope_type_id,
    startDate: data.start_date,
    endDate: data.end_date,
    student: mapStatisticsStudent(data.student),
    trend: data.trend.map(mapTrendPoint),
  }
}

export async function getAttendanceSheet(classId: number, reportDate: string): Promise<RecordSheet> {
  const data = await request<RawRecordSheet>(`/api/v1/attendances?class_id=${classId}&report_date=${reportDate}`, {}, true)
  return mapRecordSheet(data)
}

export async function saveAttendance(input: {
  classId: number
  reportDate: string
  records: Array<{ studentInfoId: number; isPresent: boolean }>
}): Promise<RecordSheet> {
  const data = await request<RawRecordSheet>('/api/v1/attendances/bulk', {
    method: 'PUT',
    body: JSON.stringify({
      class_id: input.classId,
      report_date: input.reportDate,
      records: input.records.map((record) => ({ student_info_id: record.studentInfoId, is_present: record.isPresent })),
    }),
  }, true)
  return mapRecordSheet(data)
}

export async function saveStudentRecords(input: {
  classId: number
  reportDate: string
  jumpRopeTypeId: number
  records: Array<{ studentInfoId: number; isPresent: boolean; typeCount?: number }>
}): Promise<RecordSheet> {
  const data = await request<RawRecordSheet>('/api/v1/student-logs/bulk', {
    method: 'PUT',
    body: JSON.stringify({
      class_id: input.classId,
      report_date: input.reportDate,
      jump_rope_type_id: input.jumpRopeTypeId,
      records: input.records.map((record) => ({
        student_info_id: record.studentInfoId,
        is_present: record.isPresent,
        ...(record.typeCount !== undefined ? { type_count: record.typeCount } : {}),
      })),
    }),
  }, true)
  return mapRecordSheet(data)
}

export async function createStudent(input: {
  classId: number
  name: string
  gender: string
  studentNo?: number
  studentPhone: string
  parentName: string
  parentPhone: string
  parentRelationship: string
}): Promise<Student> {
  const data = await request<RawStudent>('/api/v1/students', {
    method: 'POST',
    body: JSON.stringify({
      class_id: input.classId,
      name: input.name,
      gender: input.gender,
      ...(input.studentNo !== undefined ? { student_no: input.studentNo } : {}),
      student_phone: input.studentPhone,
      parent_name: input.parentName,
      parent_phone: input.parentPhone,
      parent_relationship: input.parentRelationship,
    }),
  }, true)
  return mapStudent(data)
}

export async function updateStudent(input: {
  id: number
  classId: number
  name: string
  gender: string
  studentNo?: number
  studentPhone: string
  parentName: string
  parentPhone: string
  parentRelationship: string
}): Promise<Student> {
  const data = await request<RawStudent>(`/api/v1/students/${input.id}`, {
    method: 'PUT',
    body: JSON.stringify({
      class_id: input.classId,
      name: input.name,
      gender: input.gender,
      ...(input.studentNo !== undefined ? { student_no: input.studentNo } : {}),
      student_phone: input.studentPhone,
      parent_name: input.parentName,
      parent_phone: input.parentPhone,
      parent_relationship: input.parentRelationship,
    }),
  }, true)
  return mapStudent(data)
}

export async function deleteStudent(classId: number, studentId: number): Promise<void> {
  await request<null>(`/api/v1/students/${studentId}?class_id=${classId}`, {
    method: 'DELETE',
  }, true)
}

export async function uploadStudents(classId: number, file: File): Promise<Student[]> {
  const form = new FormData()
  form.append('class_id', String(classId))
  form.append('file', file)
  const data = await requestForm<RawStudent[]>('/api/v1/students/upload-excel', form)
  return data.map(mapStudent)
}

export async function downloadStudentTemplate(): Promise<void> {
  const token = getSession()?.token
  if (!token) throw new ApiError('로그인이 필요합니다.', 401)
  const response = await fetch(`${API_BASE_URL}/api/v1/students/template`, {
    headers: { Authorization: `Bearer ${token}` },
  })
  if (!response.ok) throw new ApiError('양식 파일을 내려받지 못했습니다.', response.status)
  const url = URL.createObjectURL(await response.blob())
  const link = document.createElement('a')
  link.href = url
  link.download = 'student_template.xlsx'
  link.click()
  URL.revokeObjectURL(url)
}
