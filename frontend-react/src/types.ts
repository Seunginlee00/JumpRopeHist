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

export interface SchoolCandidate {
  id: number
  provider: string
  school_code: string
  office_code: string
  name: string
  address: string
  school_level: string
  office_name: string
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

export interface Student {
  id: number
  name: string
  gender: string
  studentNo?: number
  studentPhone: string
  parentName: string
  parentPhone: string
  parentRelationship: string
}

export interface StudentPage {
  items: Student[]
  page: number
  pageSize: number
  total: number
  totalPages: number
}

export interface JumpRopeType {
  id: number
  name: string
  description: string
}

export interface StudentRecord {
  studentInfoId: number
  studentId: number
  studentNo?: number
  name: string
  isPresent: boolean
  typeCount?: number
}

export interface RecordSheet {
  classId: number
  reportDate: string
  jumpRopeTypeId: number
  records: StudentRecord[]
}

export interface StatisticsTrendPoint {
  date: string
  averageCount: number
  recordCount: number
  studentCount: number
  typeCount?: number
}

export interface StatisticsStudent {
  studentInfoId: number
  studentNo?: number
  name: string
  bestCount?: number
  averageCount?: number
  latestCount?: number
  changeCount?: number
  recordCount: number
}

export interface ClassStatistics {
  classId: number
  jumpRopeTypeId: number
  startDate: string
  endDate: string
  averageCount?: number
  highestCount?: number
  recordedStudents: number
  totalStudents: number
  trend: StatisticsTrendPoint[]
  students: StatisticsStudent[]
}

export interface StudentStatistics {
  classId: number
  jumpRopeTypeId: number
  startDate: string
  endDate: string
  student: StatisticsStudent
  trend: StatisticsTrendPoint[]
}
