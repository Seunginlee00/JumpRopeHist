export interface ApiResponse<T> {
  success: boolean
  code: number
  message: string
  data?: T
  error?: string
}

export interface ApiUser {
  idx: number
  login_id?: string
  loginId?: string
  name: string
  email?: string
  user_role?: string
  userRole?: string
}

export interface User {
  id: number
  loginId: string
  name: string
  email: string
  role: string
}

export interface SchoolInfo {
  id: number
  name: string
  address: string
}

export interface ClassRoom {
  id: number
  schoolId: number
  className: string
  grade: number
  year: string
  semester: string
  studentCount: number
}
