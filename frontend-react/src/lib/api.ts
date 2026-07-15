import JSEncrypt from 'jsencrypt'
import type {
  ApiResponse,
  ApiUser,
  ClassRoom,
  SchoolCandidate,
  SchoolInfo,
  User,
} from '../types'
import { clearSession, getSession, type AuthSession } from './session'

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
    if (!token) throw new ApiError('로그인이 필요합니다.', 401)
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
    if (response.status === 401 && authenticated) clearSession()
    throw new ApiError(
      body?.error || body?.message || '요청을 처리하지 못했습니다.',
      response.status,
    )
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
  className: string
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
        class_name: input.className,
        grade: input.grade,
        year: input.year,
        semester: input.semester,
      }),
    },
    true,
  )
  return mapClass(classRoom)
}
