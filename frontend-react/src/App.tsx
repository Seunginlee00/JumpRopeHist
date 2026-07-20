import { useCallback, useEffect, useMemo, useState } from 'react'
import type { FormEvent } from 'react'
import {
  ArrowLeft,
  BarChart3,
  BookOpenCheck,
  Building2,
  ChevronLeft,
  ChevronRight,
  ChevronDown,
  ChevronsLeft,
  ChevronsRight,
  ClipboardList,
  Pencil,
  LogOut,
  Menu,
  Plus,
  RefreshCw,
  School,
  Search,
  Trash2,
  Users,
  X,
} from 'lucide-react'
import {
  Navigate,
  NavLink,
  Route,
  Routes,
  useLocation,
  useNavigate,
  useParams,
} from 'react-router-dom'
import {
  ApiError,
  addMySchool,
  changePassword,
  createClass,
  createStudent,
  deleteStudent,
  downloadStudentTemplate,
  getClasses,
  getClassStatistics,
	getAttendanceSheet,
  getJumpRopeTypes,
  getMySchools,
  getSchoolLevelSettings,
  getSchools,
  getStudentRecordSheet,
  getStudentStatistics,
  getStudents,
  login,
  register,
  saveStudentRecords,
	saveAttendance,
  uploadStudents,
  updateSchoolLevelSettings,
  updateStudent,
} from './lib/api'
import {
  clearSession,
  SESSION_EXPIRED_EVENT,
  getSession,
  saveSession,
  type AuthSession,
} from './lib/session'
import type { ClassRoom, ClassStatistics, SchoolInfo, Student, StudentStatistics } from './types'
import './App.css'

type AuthMode = 'login' | 'register' | 'password'

const NAME_PATTERN = /^[가-힣a-zA-Z\s]+$/
const MOBILE_PHONE_PATTERN = /^010-\d{4}-\d{4}$/

function todayDate() {
  const today = new Date()
  const month = String(today.getMonth() + 1).padStart(2, '0')
  const day = String(today.getDate()).padStart(2, '0')
  return `${today.getFullYear()}-${month}-${day}`
}

function daysAgoDate(days: number) {
  const date = new Date()
  date.setDate(date.getDate() - days)
  const month = String(date.getMonth() + 1).padStart(2, '0')
  const day = String(date.getDate()).padStart(2, '0')
  return `${date.getFullYear()}-${month}-${day}`
}

function App() {
  const [session, setSession] = useState<AuthSession | null>(() => getSession())
  const [sessionExpired, setSessionExpired] = useState(false)

  useEffect(() => {
    const handleSessionExpired = () => {
      setSession(null)
      setSessionExpired(true)
    }
    window.addEventListener(SESSION_EXPIRED_EVENT, handleSessionExpired)
    return () => window.removeEventListener(SESSION_EXPIRED_EVENT, handleSessionExpired)
  }, [])

  const handleLogin = (nextSession: AuthSession) => {
    saveSession(nextSession)
    setSession(nextSession)
    setSessionExpired(false)
  }

  const handleLogout = () => {
    clearSession()
    setSession(null)
    setSessionExpired(false)
  }

  return (
    <Routes>
      <Route
        path="/login"
        element={
          session ? (
            <Navigate to="/classes" replace />
          ) : (
            <AuthPage onLogin={handleLogin} sessionExpired={sessionExpired} />
          )
        }
      />
      <Route
        path="/classes"
        element={
          <ProtectedRoute session={session}>
            <ClassDashboard session={session!} onLogout={handleLogout} />
          </ProtectedRoute>
        }
      />
      <Route
        path="/classes/:classId"
        element={
          <ProtectedRoute session={session}>
            <ClassWorkspace session={session!} onLogout={handleLogout} />
          </ProtectedRoute>
        }
      />
      <Route
        path="/records"
        element={
          <ProtectedRoute session={session}>
            <RecordManagement session={session!} onLogout={handleLogout} />
          </ProtectedRoute>
        }
      />
      <Route path="/attendance" element={<ProtectedRoute session={session}><AttendanceChecklistWithBulk session={session!} onLogout={handleLogout} /></ProtectedRoute>} />
      <Route path="/statistics" element={<ProtectedRoute session={session}><StatisticsPage session={session!} onLogout={handleLogout} /></ProtectedRoute>} />
      <Route
        path="/record-history"
        element={
          <ProtectedRoute session={session}>
            <RecordHistory session={session!} onLogout={handleLogout} />
          </ProtectedRoute>
        }
      />
      <Route
        path="*"
        element={<Navigate to={session ? '/classes' : '/login'} replace />}
      />
    </Routes>
  )
}

function ProtectedRoute({
  session,
  children,
}: {
  session: AuthSession | null
  children: React.ReactNode
}) {
  return session ? children : <Navigate to="/login" replace />
}

function AuthPage({
  onLogin,
  sessionExpired,
}: {
  onLogin: (session: AuthSession) => void
  sessionExpired: boolean
}) {
  const [mode, setMode] = useState<AuthMode>('login')
  const [loading, setLoading] = useState(false)
  const [message, setMessage] = useState('')
  const [success, setSuccess] = useState(false)

  useEffect(() => {
    if (!sessionExpired) return
    setMode('login')
    setSuccess(false)
    setMessage('세션이 만료되었습니다. 다시 로그인해주세요.')
  }, [sessionExpired])

  const changeMode = (nextMode: AuthMode) => {
    setMode(nextMode)
    setMessage('')
    setSuccess(false)
  }

  return (
    <main className="auth-page">
      <section className="auth-brand">
        <div className="brand-mark large">
          <BookOpenCheck aria-hidden="true" />
        </div>
        <div>
          <p className="eyebrow">JumpRopeHist</p>
          <h1>줄넘기 기록을 한곳에서 관리하세요.</h1>
          <p className="auth-intro">
            학교와 반을 정리하고 학생별 기록과 성장 흐름을 정확한
            숫자로 남깁니다.
          </p>
        </div>
        <div className="auth-feature-list" aria-label="주요 기능">
          <span>
            <School aria-hidden="true" /> 여러 학교와 반 관리
          </span>
          <span>
            <ClipboardList aria-hidden="true" /> 학생별 기록 입력
          </span>
          <span>
            <BarChart3 aria-hidden="true" /> 통계와 결과 확인
          </span>
        </div>
      </section>

      <section className="auth-panel">
        <div className="auth-panel-inner">
          <div className="auth-mobile-brand">
            <div className="brand-mark">
              <BookOpenCheck aria-hidden="true" />
            </div>
            <strong>JumpRopeHist</strong>
          </div>
          <div className="segmented-control" aria-label="인증 방식">
            <button
              className={mode === 'login' ? 'active' : ''}
              onClick={() => changeMode('login')}
              type="button"
            >
              로그인
            </button>
            <button
              className={mode === 'register' ? 'active' : ''}
              onClick={() => changeMode('register')}
              type="button"
            >
              회원가입
            </button>
          </div>

          {mode === 'login' && (
            <LoginForm
              loading={loading}
              message={message}
              onLoading={setLoading}
              onLogin={onLogin}
              onMessage={setMessage}
              onPasswordChange={() => changeMode('password')}
            />
          )}
          {mode === 'register' && (
            <RegisterForm
              loading={loading}
              message={message}
              onLoading={setLoading}
              onLoginMode={() => changeMode('login')}
              onResult={(text, isSuccess) => {
                setMessage(text)
                setSuccess(isSuccess)
              }}
              success={success}
            />
          )}
          {mode === 'password' && (
            <PasswordForm
              loading={loading}
              message={message}
              onBack={() => changeMode('login')}
              onLoading={setLoading}
              onResult={(text, isSuccess) => {
                setMessage(text)
                setSuccess(isSuccess)
              }}
              success={success}
            />
          )}
        </div>
      </section>
    </main>
  )
}

function LoginForm({
  loading,
  message,
  onLoading,
  onMessage,
  onLogin,
  onPasswordChange,
}: {
  loading: boolean
  message: string
  onLoading: (loading: boolean) => void
  onMessage: (message: string) => void
  onLogin: (session: AuthSession) => void
  onPasswordChange: () => void
}) {
  const [loginId, setLoginId] = useState('')
  const [password, setPassword] = useState('')

  const handleSubmit = async (event: FormEvent) => {
    event.preventDefault()
    if (!loginId.trim() || !password) {
      onMessage('아이디와 비밀번호를 입력해주세요.')
      return
    }
    onLoading(true)
    onMessage('')
    try {
      onLogin(await login(loginId.trim(), password))
    } catch (error) {
      onMessage(messageFromError(error, '로그인에 실패했습니다.'))
    } finally {
      onLoading(false)
    }
  }

  return (
    <form className="auth-form" onSubmit={handleSubmit}>
      <FormHeading
        eyebrow="다시 만나서 반갑습니다"
        title="로그인"
        description="등록한 계정으로 학교와 반 기록을 이어서 관리합니다."
      />
      <Field
        autoComplete="username"
        label="아이디"
        name="loginId"
        onChange={setLoginId}
        value={loginId}
      />
      <Field
        autoComplete="current-password"
        label="비밀번호"
        name="password"
        onChange={setPassword}
        type="password"
        value={password}
      />
      {message && <Feedback message={message} />}
      <button className="primary-button wide" disabled={loading} type="submit">
        {loading ? <Spinner /> : '로그인'}
      </button>
      <button className="text-button" onClick={onPasswordChange} type="button">
        비밀번호 변경
      </button>
    </form>
  )
}

function RegisterForm({
  loading,
  message,
  success,
  onLoading,
  onResult,
  onLoginMode,
}: {
  loading: boolean
  message: string
  success: boolean
  onLoading: (loading: boolean) => void
  onResult: (message: string, success: boolean) => void
  onLoginMode: () => void
}) {
  const [loginId, setLoginId] = useState('')
  const [name, setName] = useState('')
  const [role, setRole] = useState('USER')
  const [password, setPassword] = useState('')
  const [confirmPassword, setConfirmPassword] = useState('')

  const handleSubmit = async (event: FormEvent) => {
    event.preventDefault()
    if (!loginId.trim() || !name.trim() || !password) {
      onResult('필수 항목을 모두 입력해주세요.', false)
      return
    }
    if (password !== confirmPassword) {
      onResult('비밀번호가 일치하지 않습니다.', false)
      return
    }
    onLoading(true)
    onResult('', false)
    try {
      await register({
        loginId: loginId.trim(),
        name: name.trim(),
        userRole: role,
        password,
      })
      onResult('회원가입이 완료되었습니다. 로그인해주세요.', true)
    } catch (error) {
      onResult(messageFromError(error, '회원가입에 실패했습니다.'), false)
    } finally {
      onLoading(false)
    }
  }

  return (
    <form className="auth-form" onSubmit={handleSubmit}>
      <FormHeading
        eyebrow="새 계정 만들기"
        title="회원가입"
        description="기본 정보를 입력하고 바로 학교 관리를 시작합니다."
      />
      <div className="form-grid">
        <Field
          autoComplete="username"
          label="아이디"
          name="registerId"
          onChange={setLoginId}
          value={loginId}
        />
        <Field
          autoComplete="name"
          label="이름"
          name="name"
          onChange={setName}
          value={name}
        />
      </div>
      <label className="field">
        <span>사용자 유형</span>
        <select value={role} onChange={(event) => setRole(event.target.value)}>
          <option value="USER">일반 사용자</option>
          <option value="TEACHER">선생님</option>
          <option value="ADMIN">관리자</option>
        </select>
      </label>
      <div className="form-grid">
        <Field
          autoComplete="new-password"
          label="비밀번호"
          name="registerPassword"
          onChange={setPassword}
          type="password"
          value={password}
        />
        <Field
          autoComplete="new-password"
          label="비밀번호 확인"
          name="confirmPassword"
          onChange={setConfirmPassword}
          type="password"
          value={confirmPassword}
        />
      </div>
      {message && <Feedback message={message} success={success} />}
      <button className="primary-button wide" disabled={loading} type="submit">
        {loading ? <Spinner /> : '계정 만들기'}
      </button>
      {success && (
        <button className="text-button" onClick={onLoginMode} type="button">
          로그인으로 이동
        </button>
      )}
    </form>
  )
}

function PasswordForm({
  loading,
  message,
  success,
  onLoading,
  onResult,
  onBack,
}: {
  loading: boolean
  message: string
  success: boolean
  onLoading: (loading: boolean) => void
  onResult: (message: string, success: boolean) => void
  onBack: () => void
}) {
  const [loginId, setLoginId] = useState('')
  const [password, setPassword] = useState('')
  const [confirmPassword, setConfirmPassword] = useState('')

  const handleSubmit = async (event: FormEvent) => {
    event.preventDefault()
    if (!loginId.trim() || !password || !confirmPassword) {
      onResult('모든 항목을 입력해주세요.', false)
      return
    }
    if (password !== confirmPassword) {
      onResult('새 비밀번호가 일치하지 않습니다.', false)
      return
    }
    onLoading(true)
    onResult('', false)
    try {
      await changePassword(loginId.trim(), password)
      onResult('비밀번호가 변경되었습니다. 새 비밀번호로 로그인해주세요.', true)
    } catch (error) {
      onResult(messageFromError(error, '비밀번호 변경에 실패했습니다.'), false)
    } finally {
      onLoading(false)
    }
  }

  return (
    <form className="auth-form" onSubmit={handleSubmit}>
      <button className="back-button" onClick={onBack} type="button">
        <ArrowLeft aria-hidden="true" /> 로그인으로
      </button>
      <FormHeading
        eyebrow="계정 복구"
        title="비밀번호 변경"
        description="아이디를 확인한 뒤 새로운 비밀번호로 변경합니다."
      />
      <Field
        autoComplete="username"
        label="아이디"
        name="passwordLoginId"
        onChange={setLoginId}
        value={loginId}
      />
      <Field
        autoComplete="new-password"
        label="새 비밀번호"
        name="newPassword"
        onChange={setPassword}
        type="password"
        value={password}
      />
      <Field
        autoComplete="new-password"
        label="새 비밀번호 확인"
        name="newPasswordConfirm"
        onChange={setConfirmPassword}
        type="password"
        value={confirmPassword}
      />
      {message && <Feedback message={message} success={success} />}
      <button className="primary-button wide" disabled={loading} type="submit">
        {loading ? <Spinner /> : '비밀번호 변경'}
      </button>
    </form>
  )
}

function AppShell({
  session,
  onLogout,
  children,
}: {
  session: AuthSession
  onLogout: () => void
  children: React.ReactNode
}) {
  const [mobileOpen, setMobileOpen] = useState(false)
  const location = useLocation()

  useEffect(() => setMobileOpen(false), [location.pathname])

  return (
    <div className="app-shell">
      <aside className={`sidebar ${mobileOpen ? 'open' : ''}`}>
        <div className="sidebar-header">
          <NavLink aria-label="JumpRopeHist 메인으로" className="sidebar-brand-link" to="/classes">
            <div className="brand-mark">
              <BookOpenCheck aria-hidden="true" />
            </div>
            <div className="sidebar-brand-copy">
              <strong>JumpRopeHist</strong>
              <span>줄넘기 기록부</span>
            </div>
          </NavLink>
          <button
            aria-label="메뉴 닫기"
            className="icon-button mobile-only"
            onClick={() => setMobileOpen(false)}
            type="button"
          >
            <X aria-hidden="true" />
          </button>
        </div>
        <nav className="sidebar-nav">
          <NavLink to="/classes">
            <Building2 aria-hidden="true" /> 학교와 반
          </NavLink>
          <span className="nav-disabled">
            <Users aria-hidden="true" /> 학생 관리 <small>준비 중</small>
          </span>
          <NavLink to="/records">
            <ClipboardList aria-hidden="true" /> 기록 관리
          </NavLink>
          <NavLink to="/statistics">
            <BarChart3 aria-hidden="true" /> 통계
          </NavLink>
          <NavLink to="/attendance">
            <Users aria-hidden="true" /> 출석 체크
          </NavLink>
          <NavLink to="/record-history">
            <Search aria-hidden="true" /> 기록 조회
          </NavLink>
        </nav>
        <div className="sidebar-user">
          <div className="avatar">{session.user.name.slice(0, 1)}</div>
          <div>
            <strong>{session.user.name}</strong>
            <span>{roleLabel(session.user.role)}</span>
          </div>
          <button
            aria-label="로그아웃"
            className="icon-button"
            onClick={onLogout}
            title="로그아웃"
            type="button"
          >
            <LogOut aria-hidden="true" />
          </button>
        </div>
      </aside>
      {mobileOpen && (
        <button
          aria-label="메뉴 닫기"
          className="sidebar-scrim"
          onClick={() => setMobileOpen(false)}
          type="button"
        />
      )}
      <div className="app-main">
        <header className="mobile-header">
          <button
            aria-label="메뉴 열기"
            className="icon-button"
            onClick={() => setMobileOpen(true)}
            type="button"
          >
            <Menu aria-hidden="true" />
          </button>
          <NavLink aria-label="JumpRopeHist 메인으로" className="mobile-brand-link" to="/classes">
            JumpRopeHist
          </NavLink>
          <div className="avatar small">{session.user.name.slice(0, 1)}</div>
        </header>
        {children}
      </div>
    </div>
  )
}

function ClassDashboard({
  session,
  onLogout,
}: {
  session: AuthSession
  onLogout: () => void
}) {
  const [schools, setSchools] = useState<SchoolInfo[]>([])
  const [classes, setClasses] = useState<ClassRoom[]>([])
  const [selectedSchoolId, setSelectedSchoolId] = useState<number | 'all'>('all')
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [search, setSearch] = useState('')
  const [schoolModal, setSchoolModal] = useState(false)
  const [classModal, setClassModal] = useState(false)
  const [schoolLevelModal, setSchoolLevelModal] = useState(false)
  const navigate = useNavigate()

  const loadData = useCallback(async () => {
    setLoading(true)
    setError('')
    try {
      const [schoolData, classData] = await Promise.all([
        getMySchools(),
        getClasses(),
      ])
      setSchools(schoolData)
      setClasses(classData)
      setSelectedSchoolId((current) =>
        current !== 'all' &&
        !schoolData.some((school) => school.id === current)
          ? 'all'
          : current,
      )
    } catch (loadError) {
      setError(messageFromError(loadError, '학교와 반 정보를 불러오지 못했습니다.'))
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    void loadData()
  }, [loadData])

  const schoolById = useMemo(
    () => new Map(schools.map((school) => [school.id, school])),
    [schools],
  )

  const visibleClasses = useMemo(() => {
    const keyword = search.trim().toLowerCase()
    return classes.filter((classRoom) => {
      const school = schoolById.get(classRoom.schoolId)
      const matchesSchool =
        selectedSchoolId === 'all' || classRoom.schoolId === selectedSchoolId
      const matchesKeyword =
        !keyword ||
        classRoom.className.toLowerCase().includes(keyword) ||
        school?.name.toLowerCase().includes(keyword)
      return matchesSchool && matchesKeyword
    })
  }, [classes, schoolById, search, selectedSchoolId])

  return (
    <AppShell session={session} onLogout={onLogout}>
      <main className="page">
        <div className="page-heading">
          <div>
            <p className="eyebrow">내 수업 공간</p>
            <h1>학교와 반</h1>
            <p>담당 학교를 선택하고 반별 학생 기록을 관리합니다.</p>
          </div>
          <div className="heading-actions">
            <button
              className="secondary-button"
              onClick={() => setSchoolModal(true)}
              type="button"
            >
              <School aria-hidden="true" /> 내 학교 추가
            </button>
            <button
              className="primary-button"
              disabled={schools.length === 0}
              onClick={() => setClassModal(true)}
              type="button"
            >
              <Plus aria-hidden="true" /> 반 추가
            </button>
            <button className="secondary-button" onClick={() => setSchoolLevelModal(true)} type="button">학교급 설정</button>
          </div>
        </div>

        <section className="summary-strip" aria-label="현황">
          <Summary label="담당 학교" value={schools.length} />
          <Summary label="등록 반" value={classes.length} />
          <Summary
            label="학생"
            value={classes.reduce(
              (sum, classRoom) => sum + classRoom.studentCount,
              0,
            )}
          />
        </section>

        <section className="toolbar">
          <div className="search-field">
            <Search aria-hidden="true" />
            <input
              aria-label="학교 또는 반 검색"
              onChange={(event) => setSearch(event.target.value)}
              placeholder="학교 또는 반 검색"
              value={search}
            />
          </div>
          <label className="compact-select">
            <span>학교</span>
            <select
              onChange={(event) =>
                setSelectedSchoolId(
                  event.target.value === 'all'
                    ? 'all'
                    : Number(event.target.value),
                )
              }
              value={selectedSchoolId}
            >
              <option value="all">전체 학교</option>
              {schools.map((school) => (
                <option key={school.id} value={school.id}>
                  {school.name}
                </option>
              ))}
            </select>
          </label>
          <button
            aria-label="새로고침"
            className="icon-button bordered"
            onClick={() => void loadData()}
            title="새로고침"
            type="button"
          >
            <RefreshCw aria-hidden="true" />
          </button>
        </section>

        {loading && <LoadingState />}
        {!loading && error && (
          <ErrorState error={error} onRetry={() => void loadData()} />
        )}
        {!loading && !error && schools.length === 0 && (
          <EmptyState
            action="내 학교 추가"
            description="학교 목록에서 내 학교를 선택하면 반과 학생 기록을 시작할 수 있습니다."
            icon={<School aria-hidden="true" />}
            onAction={() => setSchoolModal(true)}
            title="등록된 내 학교가 없습니다"
          />
        )}
        {!loading &&
          !error &&
          schools.length > 0 &&
          visibleClasses.length === 0 && (
            <EmptyState
              action="반 추가"
              description={
                search
                  ? '검색 조건을 바꾸거나 새로운 반을 추가해보세요.'
                  : '선택한 학교에 반을 추가하면 이곳에 표시됩니다.'
              }
              icon={<Building2 aria-hidden="true" />}
              onAction={() => setClassModal(true)}
              title={search ? '검색 결과가 없습니다' : '등록된 반이 없습니다'}
            />
          )}

        {!loading && !error && visibleClasses.length > 0 && (
          <section className="class-grid" aria-label="반 목록">
            {visibleClasses.map((classRoom) => {
              const school = schoolById.get(classRoom.schoolId)
              return (
                <button
                  className="class-card"
                  key={classRoom.id}
                  onClick={() =>
                    navigate(`/classes/${classRoom.id}`, {
                      state: { classRoom, school },
                    })
                  }
                  type="button"
                >
                  <div className="class-card-top">
                    <div className="class-icon">
                      <Users aria-hidden="true" />
                    </div>
                    <ChevronRight aria-hidden="true" />
                  </div>
                  <div>
                    <span className="school-name">
                      {school?.name ?? '학교 미지정'}
                    </span>
                    <h2>{classRoom.className}</h2>
                  </div>
                  <dl className="class-meta">
                    <Meta label="학년" value={`${classRoom.grade}학년`} />
                    <Meta
                      label="학기"
                      value={`${classRoom.year}년 ${semesterLabel(classRoom.semester)}`}
                    />
                    <Meta label="학생" value={`${classRoom.studentCount}명`} />
                  </dl>
                </button>
              )
            })}
          </section>
        )}
      </main>

      {schoolModal && (
        <SchoolModal
          onClose={() => setSchoolModal(false)}
          onCreated={(school) => {
            setSchools((current) => [...current, school])
            setSelectedSchoolId(school.id)
            setSchoolModal(false)
          }}
        />
      )}
      {classModal && (
        <ClassModal
          initialSchoolId={
            selectedSchoolId === 'all' ? schools[0]?.id : selectedSchoolId
          }
          onClose={() => setClassModal(false)}
          onCreated={(classRoom) => {
            setClasses((current) => [...current, classRoom])
            setSelectedSchoolId(classRoom.schoolId)
            setClassModal(false)
          }}
          schools={schools}
        />
      )}
      {schoolLevelModal && <SchoolLevelSettingsModal onClose={() => setSchoolLevelModal(false)} onSaved={() => { setSchoolLevelModal(false); void loadData() }} />}
    </AppShell>
  )
}

function SchoolModal({
  onClose,
  onCreated,
}: {
  onClose: () => void
  onCreated: (school: SchoolInfo) => void
}) {
  const [keyword, setKeyword] = useState('')
  const [selectedSchoolId, setSelectedSchoolId] = useState<number>()
  const [schools, setSchools] = useState<SchoolInfo[]>([])
  const [schoolsLoading, setSchoolsLoading] = useState(true)
  const [schoolsError, setSchoolsError] = useState('')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')

  useEffect(() => {
    let cancelled = false
    void getSchools()
      .then((result) => {
        if (!cancelled) setSchools(result)
      })
      .catch((loadError) => {
        if (!cancelled) {
          setSchoolsError(
            messageFromError(loadError, '학교 목록을 불러오지 못했습니다.'),
          )
        }
      })
      .finally(() => {
        if (!cancelled) setSchoolsLoading(false)
      })

    return () => {
      cancelled = true
    }
  }, [])

  const visibleSchools = useMemo(() => {
    const normalizedKeyword = keyword.trim().toLocaleLowerCase('ko-KR')
    return schools
      .filter(
        (school) =>
          !normalizedKeyword ||
          school.name.toLocaleLowerCase('ko-KR').includes(normalizedKeyword),
      )
      .sort((left, right) => left.name.localeCompare(right.name, 'ko-KR'))
  }, [keyword, schools])

  const handleSubmit = async (event: FormEvent) => {
    event.preventDefault()
    if (!selectedSchoolId) {
      setError('검색 결과에서 학교를 선택해주세요.')
      return
    }
    setLoading(true)
    setError('')
    try {
      onCreated(await addMySchool(selectedSchoolId))
    } catch (submitError) {
      setError(messageFromError(submitError, '내 학교 추가에 실패했습니다.'))
    } finally {
      setLoading(false)
    }
  }

  return (
    <Modal onClose={onClose} title="내 학교 추가">
      <form className="modal-form" onSubmit={handleSubmit}>
        <p className="modal-description">
          적재된 학교 목록에서 내 학교를 선택해주세요.
        </p>
        <Field
          autoFocus
          label="학교 검색"
          name="schoolName"
          onChange={setKeyword}
          placeholder="예: 서울초등학교"
          value={keyword}
        />
        <div className="school-search-panel">
          <span className="school-search-hint">
            {schoolsLoading
              ? '학교 목록을 불러오는 중입니다.'
              : `학교 ${visibleSchools.length.toLocaleString('ko-KR')}곳`}
          </span>
          {schoolsError && <Feedback message={schoolsError} />}
          {!schoolsLoading && !schoolsError && (
            <div className="school-candidate-list school-catalog-list" aria-label="학교 목록">
              {visibleSchools.map((school) => (
                <button
                  className={`school-candidate ${
                    selectedSchoolId === school.id ? 'selected' : ''
                  }`}
                  key={school.id}
                  onClick={() => setSelectedSchoolId(school.id)}
                  type="button"
                >
                  <strong>{school.name}</strong>
                  <span>{school.address || '주소 정보 없음'}</span>
                </button>
              ))}
              {visibleSchools.length === 0 && (
                <span className="school-search-hint">일치하는 학교가 없습니다.</span>
              )}
            </div>
          )}
        </div>
        {error && <Feedback message={error} />}
        <ModalActions loading={loading} onClose={onClose} submitLabel="내 학교 추가" />
      </form>
    </Modal>
  )
}

function SchoolLevelSettingsModal({ onClose, onSaved }: { onClose: () => void; onSaved: () => void }) {
  const [levels, setLevels] = useState<string[]>([])
  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState('')
  const allLevels = ['초등학교', '중학교', '고등학교']

  useEffect(() => {
    void getSchoolLevelSettings().then(setLevels).catch((loadError: unknown) => setError(messageFromError(loadError, '학교급 설정을 불러오지 못했습니다.'))).finally(() => setLoading(false))
  }, [])

  const toggle = (level: string) => setLevels((current) => current.includes(level) ? current.filter((item) => item !== level) : [...current, level])
  const save = async (event: FormEvent) => {
    event.preventDefault()
    if (levels.length === 0) { setError('표시할 학교급을 하나 이상 선택해주세요.'); return }
    setSaving(true); setError('')
    try { await updateSchoolLevelSettings(levels); onSaved() } catch (saveError) { setError(messageFromError(saveError, '학교급 설정 저장에 실패했습니다.')) } finally { setSaving(false) }
  }

  return <Modal onClose={onClose} title="학교급 설정"><form className="modal-form" onSubmit={save}><p className="modal-description">선택한 학교급만 학교 목록과 내 학교 목록에 표시합니다.</p>{loading ? <LoadingState /> : allLevels.map((level) => <label className="setting-check" key={level}><input checked={levels.includes(level)} onChange={() => toggle(level)} type="checkbox" />{level}</label>)}{error && <Feedback message={error} />}<ModalActions loading={saving} onClose={onClose} submitLabel="저장" /></form></Modal>
}

function ClassModal({
  schools,
  initialSchoolId,
  onClose,
  onCreated,
}: {
  schools: SchoolInfo[]
  initialSchoolId?: number
  onClose: () => void
  onCreated: (classRoom: ClassRoom) => void
}) {
  const [schoolId, setSchoolId] = useState(initialSchoolId ?? schools[0]?.id)
  const [grade, setGrade] = useState('1')
  const [className, setClassName] = useState('')
  const [year, setYear] = useState(String(new Date().getFullYear()))
  const [semester, setSemester] = useState('1')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')

  const handleSubmit = async (event: FormEvent) => {
    event.preventDefault()
    if (!schoolId) {
      setError('학교를 선택해주세요.')
      return
    }
    const gradeNumber = Number(grade)
    if (!Number.isInteger(gradeNumber) || gradeNumber < 1) {
      setError('학년을 확인해주세요.')
      return
    }
    if (!year.trim()) {
      setError('학년도를 입력해주세요.')
      return
    }
    setLoading(true)
    setError('')
    try {
      onCreated(
        await createClass({
          schoolId,
          className: className.trim() || undefined,
          grade: gradeNumber,
          year: year.trim(),
          semester,
        }),
      )
    } catch (submitError) {
      setError(messageFromError(submitError, '반 추가에 실패했습니다.'))
    } finally {
      setLoading(false)
    }
  }

  return (
    <Modal onClose={onClose} title="반 추가">
      <form className="modal-form" onSubmit={handleSubmit}>
        <label className="field">
          <span>학교</span>
          <select
            onChange={(event) => setSchoolId(Number(event.target.value))}
            value={schoolId}
          >
            {schools.map((school) => (
              <option key={school.id} value={school.id}>
                {school.name}
              </option>
            ))}
          </select>
        </label>
        <NumberField
          label="학년"
          min="1"
          name="grade"
          onChange={setGrade}
          value={grade}
        />
        <div className="form-grid">
          <Field
            label="학년도"
            name="year"
            onChange={setYear}
            value={year}
          />
          <label className="field">
            <span>학기</span>
            <select
              onChange={(event) => setSemester(event.target.value)}
              value={semester}
            >
              <option value="1">1학기</option>
              <option value="2">2학기</option>
            </select>
          </label>
        </div>
        <Field
          label="반 이름 (선택)"
          name="className"
          onChange={setClassName}
          placeholder="예: 방과후 줄넘기반"
          value={className}
        />
        <div className="generated-name">
          {className.trim() ? (
            <>저장될 반 이름 <strong>{className.trim()}</strong></>
          ) : (
            <>반 이름을 비우면 <strong>{schools.find((school) => school.id === schoolId)?.name ?? '선택한 학교'} {grade || '-'}학년 A반</strong> 형식으로 다음 알파벳 반이 자동 생성됩니다.</>
          )}
        </div>
        {error && <Feedback message={error} />}
        <ModalActions loading={loading} onClose={onClose} submitLabel="반 추가" />
      </form>
    </Modal>
  )
}

function AttendanceChecklistWithBulk({ session, onLogout }: { session: AuthSession; onLogout: () => void }) {
  const [classes, setClasses] = useState<ClassRoom[]>([]); const [classId, setClassId] = useState(0); const [reportDate, setReportDate] = useState(todayDate)
  const [records, setRecords] = useState<Array<{ studentInfoId: number; studentNo?: number; name: string; isPresent: boolean }>>([]); const [loading, setLoading] = useState(true); const [saving, setSaving] = useState(false); const [error, setError] = useState(''); const [message, setMessage] = useState('')
  useEffect(() => { void getClasses().then((items) => { setClasses(items); setClassId(items[0]?.id ?? 0) }).catch((err) => setError(messageFromError(err, '반을 불러오지 못했습니다.'))).finally(() => setLoading(false)) }, [])
  useEffect(() => { if (!classId || !reportDate) return; setLoading(true); void getAttendanceSheet(classId, reportDate).then((sheet) => setRecords(sheet.records.map(({ studentInfoId, studentNo, name, isPresent }) => ({ studentInfoId, studentNo, name, isPresent })))).catch((err) => setError(messageFromError(err, '출석 정보를 불러오지 못했습니다.'))).finally(() => setLoading(false)) }, [classId, reportDate])
  const save = async () => { setSaving(true); try { await saveAttendance({ classId, reportDate, records: records.map((record) => ({ studentInfoId: record.studentInfoId, isPresent: record.isPresent })) }); setMessage('출석을 저장했습니다.') } catch (err) { setError(messageFromError(err, '출석 저장에 실패했습니다.')) } finally { setSaving(false) } }
  const setAll = (isPresent: boolean) => setRecords((current) => current.map((record) => ({ ...record, isPresent })))
  return <AppShell session={session} onLogout={onLogout}><main className="page"><div className="page-heading"><div><p className="eyebrow">수업 출석</p><h1>출석 체크</h1><p>전체 처리 후 학생별로 다시 조정할 수 있습니다.</p></div></div><section className="record-panel"><div className="record-controls"><label className="field"><span>반</span><select onChange={(event) => setClassId(Number(event.target.value))} value={classId}>{classes.map((item) => <option key={item.id} value={item.id}>{item.className}</option>)}</select></label><label className="field"><span>수업 날짜</span><input onChange={(event) => setReportDate(event.target.value)} type="date" value={reportDate} /></label></div>{error && <Feedback message={error} />}{message && <Feedback message={message} success />}{loading ? <LoadingState /> : records.length === 0 ? <EmptyState description="이 반에 학생을 등록하면 출석을 체크할 수 있습니다." icon={<Users aria-hidden="true" />} title="출석할 학생이 없습니다" /> : <><div className="attendance-bulk-actions"><button className="secondary-button" onClick={() => setAll(true)} type="button">전체 출석</button><button className="secondary-button" onClick={() => setAll(false)} type="button">전체 결석</button></div><div className="attendance-check-list">{records.map((record) => <div className="attendance-check-row" key={record.studentInfoId}><span>{record.studentNo ? `${record.studentNo}번 ` : ''}{record.name}</span><div aria-label={`${record.name} 출석 상태`} className="attendance-status-toggle" role="group"><button aria-pressed={record.isPresent} className={record.isPresent ? 'active present' : ''} onClick={() => setRecords((current) => current.map((item) => item.studentInfoId === record.studentInfoId ? { ...item, isPresent: true } : item))} type="button">출석</button><button aria-pressed={!record.isPresent} className={!record.isPresent ? 'active absent' : ''} onClick={() => setRecords((current) => current.map((item) => item.studentInfoId === record.studentInfoId ? { ...item, isPresent: false } : item))} type="button">결석</button></div></div>)}</div><div className="record-save-bar"><span>학생별 출석 또는 결석을 선택한 뒤 저장하세요.</span><button className="primary-button" disabled={saving} onClick={() => void save()} type="button">{saving ? <Spinner /> : '출석 저장'}</button></div></>}</section></main></AppShell>
}

function AttendanceChecklist({ session, onLogout }: { session: AuthSession; onLogout: () => void }) {
  const [classes, setClasses] = useState<ClassRoom[]>([])
  const [classId, setClassId] = useState(0)
  const [reportDate, setReportDate] = useState(todayDate)
  const [records, setRecords] = useState<Array<{ studentInfoId: number; studentNo?: number; name: string; isPresent: boolean }>>([])
  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState('')
  const [message, setMessage] = useState('')

  useEffect(() => { void getClasses().then((items) => { setClasses(items); setClassId(items[0]?.id ?? 0) }).catch((err) => setError(messageFromError(err, '반을 불러오지 못했습니다.'))).finally(() => setLoading(false)) }, [])
  useEffect(() => {
    if (!classId || !reportDate) return
    setLoading(true); setError('')
    void getAttendanceSheet(classId, reportDate).then((sheet) => setRecords(sheet.records.map(({ studentInfoId, studentNo, name, isPresent }) => ({ studentInfoId, studentNo, name, isPresent })))).catch((err) => setError(messageFromError(err, '출석 정보를 불러오지 못했습니다.'))).finally(() => setLoading(false))
  }, [classId, reportDate])
  const save = async () => { setSaving(true); setError(''); try { await saveAttendance({ classId, reportDate, records: records.map((record) => ({ studentInfoId: record.studentInfoId, isPresent: record.isPresent })) }); setMessage('출석을 저장했습니다.') } catch (err) { setError(messageFromError(err, '출석 저장에 실패했습니다.')) } finally { setSaving(false) } }

  return <AppShell session={session} onLogout={onLogout}><main className="page"><div className="page-heading"><div><p className="eyebrow">수업 출석</p><h1>출석 체크</h1><p>반을 선택한 뒤, 출석한 학생만 체크하세요.</p></div></div><section className="record-panel"><div className="record-controls"><label className="field"><span>반</span><select onChange={(event) => setClassId(Number(event.target.value))} value={classId}>{classes.map((item) => <option key={item.id} value={item.id}>{item.className}</option>)}</select></label><label className="field"><span>수업 날짜</span><input onChange={(event) => setReportDate(event.target.value)} type="date" value={reportDate} /></label></div>{error && <Feedback message={error} />}{message && <Feedback message={message} success />}{loading ? <LoadingState /> : <><div className="attendance-check-list">{records.map((record) => <label className="attendance-check-row" key={record.studentInfoId}><input checked={record.isPresent} onChange={(event) => setRecords((current) => current.map((item) => item.studentInfoId === record.studentInfoId ? { ...item, isPresent: event.target.checked } : item))} type="checkbox" /><span>{record.studentNo ? `${record.studentNo}번 ` : ''}{record.name}</span><strong>{record.isPresent ? '출석' : '결석'}</strong></label>)}</div><div className="record-save-bar"><span>체크하면 출석, 해제하면 결석으로 저장됩니다.</span><button className="primary-button" disabled={saving} onClick={() => void save()} type="button">{saving ? <Spinner /> : '출석 저장'}</button></div></>}</section></main></AppShell>
}

void AttendanceChecklist

function AttendanceManagement({ session, onLogout }: { session: AuthSession; onLogout: () => void }) {
  const [classes, setClasses] = useState<ClassRoom[]>([])
  const [classId, setClassId] = useState(0)
  const [reportDate, setReportDate] = useState(todayDate)
  const [records, setRecords] = useState<Array<{ studentInfoId: number; studentNo?: number; name: string; isPresent: boolean }>>([])
  const [selectedAbsent, setSelectedAbsent] = useState<number[]>([])
  const [selectedPresent, setSelectedPresent] = useState<number[]>([])
  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState('')
  const [message, setMessage] = useState('')

  useEffect(() => { void getClasses().then((items) => { setClasses(items); setClassId(items[0]?.id ?? 0) }).catch((err) => setError(messageFromError(err, '반을 불러오지 못했습니다.'))).finally(() => setLoading(false)) }, [])
  useEffect(() => {
    if (!classId || !reportDate) return
    setLoading(true); setError('')
    void getAttendanceSheet(classId, reportDate).then((sheet) => setRecords(sheet.records.map(({ studentInfoId, studentNo, name, isPresent }) => ({ studentInfoId, studentNo, name, isPresent })))).catch((err) => setError(messageFromError(err, '출석 정보를 불러오지 못했습니다.'))).finally(() => setLoading(false))
  }, [classId, reportDate])
  const move = (ids: number[], isPresent: boolean) => { const chosen = new Set(ids); setRecords((current) => current.map((record) => chosen.has(record.studentInfoId) ? { ...record, isPresent } : record)); setSelectedAbsent([]); setSelectedPresent([]) }
  const toggle = (id: number, present: boolean) => { const setter = present ? setSelectedPresent : setSelectedAbsent; setter((current) => current.includes(id) ? current.filter((item) => item !== id) : [...current, id]) }
  const save = async () => { setSaving(true); setError(''); try { await saveAttendance({ classId, reportDate, records: records.map((record) => ({ studentInfoId: record.studentInfoId, isPresent: record.isPresent })) }); setMessage('출석을 저장했습니다.') } catch (err) { setError(messageFromError(err, '출석 저장에 실패했습니다.')) } finally { setSaving(false) } }
  const list = (present: boolean, selected: number[]) => records.filter((record) => record.isPresent === present).map((record) => <button className={selected.includes(record.studentInfoId) ? 'attendance-item selected' : 'attendance-item'} key={record.studentInfoId} onClick={() => toggle(record.studentInfoId, present)} type="button">{record.studentNo ? `${record.studentNo}번 ` : ''}{record.name}</button>)

  return <AppShell session={session} onLogout={onLogout}><main className="page"><div className="page-heading"><div><p className="eyebrow">수업 출석</p><h1>출석 체크</h1><p>오늘 수업에 참여한 학생을 선택하고 저장합니다.</p></div></div><section className="record-panel"><div className="record-controls"><label className="field"><span>반</span><select onChange={(event) => setClassId(Number(event.target.value))} value={classId}>{classes.map((item) => <option key={item.id} value={item.id}>{item.className}</option>)}</select></label><label className="field"><span>수업 날짜</span><input onChange={(event) => setReportDate(event.target.value)} type="date" value={reportDate} /></label></div>{error && <Feedback message={error} />}{message && <Feedback message={message} success />}{loading ? <LoadingState /> : <><div className="attendance-picker"><div className="attendance-column"><strong>결석 학생</strong><div className="attendance-list">{list(false, selectedAbsent)}</div></div><div className="attendance-actions"><button disabled={!selectedAbsent.length} onClick={() => move(selectedAbsent, true)} type="button">&gt;</button><button disabled={!selectedPresent.length} onClick={() => move(selectedPresent, false)} type="button">&lt;</button></div><div className="attendance-column"><strong>오늘 참여 학생</strong><div className="attendance-list">{list(true, selectedPresent)}</div></div></div><div className="record-save-bar"><span>여러 명을 선택해 한 번에 이동할 수 있습니다.</span><button className="primary-button" disabled={saving} onClick={() => void save()} type="button">{saving ? <Spinner /> : '출석 저장'}</button></div></>}</section></main></AppShell>
}

void AttendanceManagement

function StatisticsPage({
  session,
  onLogout,
}: {
  session: AuthSession
  onLogout: () => void
}) {
  const location = useLocation()
  const navigate = useNavigate()
  const requestedClassId = Number(new URLSearchParams(location.search).get('classId'))
  const [classes, setClasses] = useState<ClassRoom[]>([])
  const [types, setTypes] = useState<Array<{ id: number; name: string }>>([])
  const [classId, setClassId] = useState(requestedClassId || 0)
  const [jumpRopeTypeId, setJumpRopeTypeId] = useState(0)
  const [startDate, setStartDate] = useState(daysAgoDate(27))
  const [endDate, setEndDate] = useState(todayDate)
  const [view, setView] = useState<'class' | 'student'>('class')
  const [selectedStudentId, setSelectedStudentId] = useState(0)
  const [studentPickerOpen, setStudentPickerOpen] = useState(false)
  const [classStatistics, setClassStatistics] = useState<ClassStatistics | null>(null)
  const [studentStatistics, setStudentStatistics] = useState<StudentStatistics | null>(null)
  const [loadingOptions, setLoadingOptions] = useState(true)
  const [loadingStatistics, setLoadingStatistics] = useState(false)
  const [error, setError] = useState('')

  useEffect(() => {
    void Promise.all([getClasses(), getJumpRopeTypes()])
      .then(([loadedClasses, loadedTypes]) => {
        setClasses(loadedClasses)
        setTypes(loadedTypes)
        setClassId((current) => current || loadedClasses[0]?.id || 0)
        setJumpRopeTypeId((current) => current || loadedTypes[0]?.id || 0)
      })
      .catch((loadError) => setError(messageFromError(loadError, '통계 조건을 불러오지 못했습니다.')))
      .finally(() => setLoadingOptions(false))
  }, [])

  useEffect(() => {
    if (!classId || !jumpRopeTypeId || !startDate || !endDate) return
    setLoadingStatistics(true)
    setError('')
    void getClassStatistics({ classId, jumpRopeTypeId, startDate, endDate })
      .then((data) => {
        setClassStatistics(data)
        setSelectedStudentId((current) => current || data.students[0]?.studentInfoId || 0)
      })
      .catch((loadError) => setError(messageFromError(loadError, '반 통계를 불러오지 못했습니다.')))
      .finally(() => setLoadingStatistics(false))
  }, [classId, jumpRopeTypeId, startDate, endDate])

  useEffect(() => {
    if (view !== 'student' || !classId || !jumpRopeTypeId || !selectedStudentId) return
    setLoadingStatistics(true)
    setError('')
    void getStudentStatistics({ classId, studentInfoId: selectedStudentId, jumpRopeTypeId, startDate, endDate })
      .then(setStudentStatistics)
      .catch((loadError) => setError(messageFromError(loadError, '학생 통계를 불러오지 못했습니다.')))
      .finally(() => setLoadingStatistics(false))
  }, [view, classId, jumpRopeTypeId, selectedStudentId, startDate, endDate])

  const selectedClass = classes.find((item) => item.id === classId)
  const trend = view === 'student' ? studentStatistics?.trend ?? [] : classStatistics?.trend ?? []
  const maxTrend = Math.max(...trend.map((point) => point.averageCount), 1)
  const student = studentStatistics?.student

  return (
    <AppShell session={session} onLogout={onLogout}>
      <main className="page">
        <button className="back-button" onClick={() => navigate(classId ? `/classes/${classId}` : '/classes', { state: selectedClass ? { classRoom: selectedClass } : undefined })} type="button">
          <ArrowLeft aria-hidden="true" /> 반 상세
        </button>
        <div className="page-heading">
          <div><p className="eyebrow">수행 기록</p><h1>통계</h1><p>반 전체 흐름과 학생별 성장 기록을 기간별로 확인합니다.</p></div>
        </div>
        <section className="statistics-panel">
          <div className="record-controls statistics-controls">
            <label className="field"><span>반</span><select onChange={(event) => setClassId(Number(event.target.value))} value={classId}>{classes.map((item) => <option key={item.id} value={item.id}>{item.className}</option>)}</select></label>
            <label className="field"><span>종목</span><select onChange={(event) => setJumpRopeTypeId(Number(event.target.value))} value={jumpRopeTypeId}>{types.map((item) => <option key={item.id} value={item.id}>{item.name}</option>)}</select></label>
            <label className="field"><span>시작일</span><input max={endDate} onChange={(event) => setStartDate(event.target.value)} type="date" value={startDate} /></label>
            <label className="field"><span>종료일</span><input min={startDate} onChange={(event) => setEndDate(event.target.value)} type="date" value={endDate} /></label>
          </div>
          <div className="statistics-tabs" role="tablist">
            <button aria-selected={view === 'class'} className={view === 'class' ? 'active' : ''} onClick={() => setView('class')} role="tab" type="button"><Users aria-hidden="true" /> 반 전체</button>
            <button aria-selected={view === 'student'} className={view === 'student' ? 'active' : ''} onClick={() => setView('student')} role="tab" type="button"><BarChart3 aria-hidden="true" /> 학생 개별</button>
          </div>
          {error && <Feedback message={error} />}
          {loadingOptions || loadingStatistics ? <LoadingState /> : !classId ? <EmptyState description="반을 추가한 뒤 통계를 확인할 수 있습니다." icon={<Building2 aria-hidden="true" />} title="등록된 반이 없습니다" /> : !classStatistics?.totalStudents ? <EmptyState description="학생을 등록하고 기록을 입력하면 반과 학생별 통계가 표시됩니다." icon={<Users aria-hidden="true" />} title="등록된 학생이 없습니다" /> : view === 'class' ? (
            <>
              <div className="statistics-summary">
                <StatisticCard label="반 평균" value={classStatistics.averageCount === undefined ? '-' : `${classStatistics.averageCount.toFixed(1)}회`} />
                <StatisticCard label="최고 기록" value={classStatistics.highestCount === undefined ? '-' : `${classStatistics.highestCount}회`} />
                <StatisticCard label="기록 학생" value={`${classStatistics.recordedStudents} / ${classStatistics.totalStudents}명`} />
              </div>
              <TrendChart points={trend} maxValue={maxTrend} title="반 평균 추이" valueLabel={(point) => `${point.averageCount.toFixed(1)}회`} />
              <section className="statistics-students"><div><p className="eyebrow">학생 목록</p><h2>학생별 기록 요약</h2></div><div className="statistics-student-list">{classStatistics.students.map((item) => <button className="statistics-student-row" key={item.studentInfoId} onClick={() => { setSelectedStudentId(item.studentInfoId); setView('student') }} type="button"><span>{item.studentNo ? `${item.studentNo}번 ` : ''}{item.name}</span><strong>{item.latestCount === undefined ? '기록 없음' : `${item.latestCount}회`}</strong><small>{item.changeCount === undefined ? '' : `${item.changeCount >= 0 ? '+' : ''}${item.changeCount}회 변화`}</small></button>)}</div></section>
            </>
          ) : (
            <>
              <div className="student-statistics-select">
                <span>학생</span>
                <button aria-expanded={studentPickerOpen} className="student-picker-button" onClick={() => setStudentPickerOpen((open) => !open)} type="button">
                  {classStatistics.students.find((item) => item.studentInfoId === selectedStudentId)?.name ?? '학생 선택'} <ChevronDown aria-hidden="true" />
                </button>
                {studentPickerOpen && <div className="student-picker-menu">{classStatistics.students.map((item) => <button className={item.studentInfoId === selectedStudentId ? 'selected' : ''} key={item.studentInfoId} onClick={() => { setSelectedStudentId(item.studentInfoId); setStudentPickerOpen(false) }} type="button">{item.studentNo ? `${item.studentNo}번 ` : ''}{item.name}</button>)}</div>}
              </div>
              {student && <><div className="statistics-summary"><StatisticCard label="최고 기록" value={student.bestCount === undefined ? '-' : `${student.bestCount}회`} /><StatisticCard label="평균 기록" value={student.averageCount === undefined ? '-' : `${student.averageCount.toFixed(1)}회`} /><StatisticCard label="첫 기록 대비" value={student.changeCount === undefined ? '-' : `${student.changeCount >= 0 ? '+' : ''}${student.changeCount}회`} /></div><TrendChart points={trend} maxValue={maxTrend} title={`${student.name} 학생의 기록 추이`} valueLabel={(point) => `${point.typeCount ?? point.averageCount}회`} /></>}
            </>
          )}
        </section>
      </main>
    </AppShell>
  )
}

function StatisticCard({ label, value }: { label: string; value: string }) {
  return <div className="statistic-card"><span>{label}</span><strong>{value}</strong></div>
}

function TrendChart({ points, maxValue, title, valueLabel }: { points: Array<{ date: string; averageCount: number; typeCount?: number }>; maxValue: number; title: string; valueLabel: (point: { date: string; averageCount: number; typeCount?: number }) => string }) {
  return <section className="trend-card"><div><p className="eyebrow">기간 변화</p><h2>{title}</h2></div>{points.length === 0 ? <p className="trend-empty">선택한 기간에 저장된 기록이 없습니다.</p> : <div className="trend-bars">{points.map((point) => <div className="trend-bar" key={point.date}><span>{valueLabel(point)}</span><i style={{ height: `${Math.max((point.averageCount / maxValue) * 100, 4)}%` }} /><small>{point.date.slice(5).replace('-', '.')}</small></div>)}</div>}</section>
}

function RecordHistory({
  session,
  onLogout,
}: {
  session: AuthSession
  onLogout: () => void
}) {
  const [classes, setClasses] = useState<ClassRoom[]>([])
  const [types, setTypes] = useState<Array<{ id: number; name: string }>>([])
  const [classId, setClassId] = useState(0)
  const [jumpRopeTypeId, setJumpRopeTypeId] = useState(0)
  const [reportDate, setReportDate] = useState(todayDate)
  const [records, setRecords] = useState<Array<{ studentInfoId: number; studentNo?: number; name: string; isPresent: boolean; count?: number }>>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  useEffect(() => {
    void Promise.all([getClasses(), getJumpRopeTypes()]).then(([loadedClasses, loadedTypes]) => {
      setClasses(loadedClasses)
      setTypes(loadedTypes)
      setClassId(loadedClasses[0]?.id ?? 0)
      setJumpRopeTypeId(loadedTypes[0]?.id ?? 0)
    }).catch((loadError) => setError(messageFromError(loadError, '조회 조건을 불러오지 못했습니다.'))).finally(() => setLoading(false))
  }, [])

  useEffect(() => {
    if (!classId || !jumpRopeTypeId || !reportDate) return
    setLoading(true)
    setError('')
    void getStudentRecordSheet(classId, reportDate, jumpRopeTypeId).then((sheet) => {
      setRecords(sheet.records.map((record) => ({ ...record, count: record.typeCount })))
    }).catch((loadError) => setError(messageFromError(loadError, '저장된 기록을 불러오지 못했습니다.'))).finally(() => setLoading(false))
  }, [classId, jumpRopeTypeId, reportDate])

  return (
    <AppShell session={session} onLogout={onLogout}>
      <main className="page">
        <div className="page-heading"><div><p className="eyebrow">수행 기록</p><h1>기록 조회</h1><p>저장된 수업 기록을 읽기 전용으로 확인합니다.</p></div></div>
        <section className="record-panel">
          <div className="record-controls">
            <label className="field"><span>반</span><select onChange={(event) => setClassId(Number(event.target.value))} value={classId}>{classes.map((classRoom) => <option key={classRoom.id} value={classRoom.id}>{classRoom.className}</option>)}</select></label>
            <label className="field"><span>기록 날짜</span><input onChange={(event) => setReportDate(event.target.value)} type="date" value={reportDate} /></label>
            <label className="field"><span>줄넘기 종목</span><select onChange={(event) => setJumpRopeTypeId(Number(event.target.value))} value={jumpRopeTypeId}>{types.map((type) => <option key={type.id} value={type.id}>{type.name}</option>)}</select></label>
          </div>
          {error && <Feedback message={error} />}
          {loading ? <LoadingState /> : records.length === 0 ? <EmptyState description="선택한 반에 등록된 학생이 없습니다." icon={<Users aria-hidden="true" />} title="학생이 없습니다" /> : (
            <div className="record-list record-history-list">
              {records.map((record) => <div className="record-row" key={record.studentInfoId}><span className="record-student">{record.studentNo ? `${record.studentNo}번 ` : ''}{record.name}</span><strong>{record.isPresent ? (record.count === undefined ? '미입력' : `${record.count}회`) : '결석'}</strong></div>)}
            </div>
          )}
        </section>
      </main>
    </AppShell>
  )
}

function RecordManagement({
  session,
  onLogout,
}: {
  session: AuthSession
  onLogout: () => void
}) {
  const [classes, setClasses] = useState<ClassRoom[]>([])
  const [types, setTypes] = useState<Array<{ id: number; name: string }>>([])
  const [classId, setClassId] = useState(0)
  const [jumpRopeTypeId, setJumpRopeTypeId] = useState(0)
  const [reportDate, setReportDate] = useState(todayDate)
  const [records, setRecords] = useState<Array<{ studentInfoId: number; studentNo?: number; name: string; isPresent: boolean; count: string }>>([])
	const [selectedAbsentStudentIds, setSelectedAbsentStudentIds] = useState<number[]>([])
	const [selectedPresentStudentIds, setSelectedPresentStudentIds] = useState<number[]>([])
	const [activePresentStudentId, setActivePresentStudentId] = useState(0)
  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState('')
  const [message, setMessage] = useState('')

  useEffect(() => {
    const loadOptions = async () => {
      setLoading(true)
      setError('')
      try {
        const [loadedClasses, loadedTypes] = await Promise.all([getClasses(), getJumpRopeTypes()])
        setClasses(loadedClasses)
        setTypes(loadedTypes)
        setClassId((current) => current || loadedClasses[0]?.id || 0)
        setJumpRopeTypeId((current) => current || loadedTypes[0]?.id || 0)
      } catch (loadError) {
        setError(messageFromError(loadError, '기록 관리 정보를 불러오지 못했습니다.'))
      } finally {
        setLoading(false)
      }
    }
    void loadOptions()
  }, [])

  useEffect(() => {
    if (!classId || !jumpRopeTypeId || !reportDate) return
    const loadRecords = async () => {
      setLoading(true)
      setError('')
      setMessage('')
      try {
        const sheet = await getStudentRecordSheet(classId, reportDate, jumpRopeTypeId)
        setRecords(sheet.records.map((record) => ({
          studentInfoId: record.studentInfoId,
          studentNo: record.studentNo,
          name: record.name,
			isPresent: record.isPresent,
          count: record.typeCount?.toString() ?? '',
        })))
		setActivePresentStudentId(sheet.records.find((record) => record.isPresent)?.studentInfoId ?? 0)
		setSelectedAbsentStudentIds([])
		setSelectedPresentStudentIds([])
      } catch (loadError) {
        setError(messageFromError(loadError, '학생 기록을 불러오지 못했습니다.'))
      } finally {
        setLoading(false)
      }
    }
    void loadRecords()
  }, [classId, jumpRopeTypeId, reportDate])

  const moveStudents = (studentInfoIds: number[], isPresent: boolean) => {
    if (studentInfoIds.length === 0) return
    const selectedIds = new Set(studentInfoIds)
    setRecords((current) => current.map((record) => (
      selectedIds.has(record.studentInfoId) ? { ...record, isPresent } : record
    )))
    if (isPresent) {
      setActivePresentStudentId(studentInfoIds[0])
      setSelectedPresentStudentIds([])
      setSelectedAbsentStudentIds([])
    } else {
      if (selectedIds.has(activePresentStudentId)) setActivePresentStudentId(0)
      setSelectedAbsentStudentIds([])
      setSelectedPresentStudentIds([])
    }
  }

  const saveRecords = async () => {
    if (!classId || !jumpRopeTypeId) return
    setSaving(true)
    setError('')
    setMessage('')
    try {
      const sheet = await saveStudentRecords({
        classId,
        reportDate,
        jumpRopeTypeId,
        records: records.map((record) => ({
          studentInfoId: record.studentInfoId,
			isPresent: record.isPresent,
          ...(record.count === '' ? {} : { typeCount: Number(record.count) }),
        })),
      })
      setRecords(sheet.records.map((record) => ({
        studentInfoId: record.studentInfoId,
        studentNo: record.studentNo,
        name: record.name,
		isPresent: record.isPresent,
        count: record.typeCount?.toString() ?? '',
      })))
      setMessage('학생 기록을 저장했습니다.')
    } catch (saveError) {
      setError(messageFromError(saveError, '학생 기록 저장에 실패했습니다.'))
    } finally {
      setSaving(false)
    }
  }

  return (
    <AppShell session={session} onLogout={onLogout}>
      <main className="page">
        <div className="page-heading">
          <div>
            <p className="eyebrow">수행 기록</p>
            <h1>기록 관리</h1>
            <p>날짜와 종목을 선택한 뒤 학생별 줄넘기 횟수를 입력합니다.</p>
          </div>
        </div>
        <section className="record-panel">
          <div className="record-controls">
            <label className="field">
              <span>반</span>
              <select onChange={(event) => setClassId(Number(event.target.value))} value={classId}>
                {classes.length === 0 ? <option value={0}>등록된 반 없음</option> : classes.map((classRoom) => <option key={classRoom.id} value={classRoom.id}>{classRoom.className}</option>)}
              </select>
            </label>
            <label className="field">
              <span>기록 날짜</span>
              <input onChange={(event) => setReportDate(event.target.value)} type="date" value={reportDate} />
            </label>
            <label className="field">
              <span>줄넘기 종목</span>
              <select onChange={(event) => setJumpRopeTypeId(Number(event.target.value))} value={jumpRopeTypeId}>
                {types.length === 0 ? <option value={0}>등록된 종목 없음</option> : types.map((type) => <option key={type.id} value={type.id}>{type.name}</option>)}
              </select>
            </label>
          </div>
          {error && <Feedback message={error} />}
          {message && <Feedback message={message} success />}
          {loading ? <LoadingState /> : !classId ? (
            <EmptyState description="먼저 학교와 반 관리에서 반을 추가해주세요." icon={<Building2 aria-hidden="true" />} title="등록된 반이 없습니다" />
          ) : records.length === 0 ? (
            <EmptyState description="이 반에 학생을 등록하면 기록을 입력할 수 있습니다." icon={<Users aria-hidden="true" />} title="등록된 학생이 없습니다" />
          ) : (
            <>
              <div className="attendance-picker" hidden>
                <div className="attendance-column">
                  <strong>전체 학생</strong>
                  <div className="attendance-list">
                    {records.filter((record) => !record.isPresent).map((record) => (
                      <button className={selectedAbsentStudentIds.includes(record.studentInfoId) ? 'attendance-item selected' : 'attendance-item'} key={record.studentInfoId} onClick={() => setSelectedAbsentStudentIds((current) => current.includes(record.studentInfoId) ? current.filter((id) => id !== record.studentInfoId) : [...current, record.studentInfoId])} type="button">
                        {record.studentNo ? `${record.studentNo}번 ` : ''}{record.name}
                      </button>
                    ))}
                  </div>
                </div>
                <div className="attendance-actions">
                  <button aria-label="참여 학생으로 이동" disabled={selectedAbsentStudentIds.length === 0} onClick={() => moveStudents(selectedAbsentStudentIds, true)} type="button">&gt;</button>
                  <button aria-label="전체 학생으로 이동" disabled={selectedPresentStudentIds.length === 0} onClick={() => moveStudents(selectedPresentStudentIds, false)} type="button">&lt;</button>
                </div>
                <div className="attendance-column">
                  <strong>오늘 참여 학생</strong>
                  <div className="attendance-list">
                    {records.filter((record) => record.isPresent).map((record) => (
                      <button className={selectedPresentStudentIds.includes(record.studentInfoId) ? 'attendance-item selected' : 'attendance-item'} key={record.studentInfoId} onClick={() => { setActivePresentStudentId(record.studentInfoId); setSelectedPresentStudentIds((current) => current.includes(record.studentInfoId) ? current.filter((id) => id !== record.studentInfoId) : [...current, record.studentInfoId]) }} type="button">
                        {record.studentNo ? `${record.studentNo}번 ` : ''}{record.name}
                      </button>
                    ))}
                  </div>
                </div>
              </div>
              <div className="record-list">
                {records.filter((record) => record.isPresent && record.studentInfoId === activePresentStudentId).map((record) => (
                  <label className="record-row" key={record.studentInfoId}>
                    <span className="record-student">{record.studentNo ? `${record.studentNo}번 ` : ''}{record.name}</span>
                    <input aria-label={`${record.name} 학생 횟수`} inputMode="numeric" min="0" onChange={(event) => setRecords((current) => current.map((item) => item.studentInfoId === record.studentInfoId ? { ...item, count: event.target.value.replace(/\D/g, '') } : item))} placeholder="횟수 입력" type="text" value={record.count} />
                    <span className="record-unit">회</span>
                  </label>
                ))}
              </div>
              <div className="record-save-bar">
                <span>빈 칸으로 저장하면 해당 학생의 기존 기록은 삭제됩니다.</span>
                <button className="primary-button" disabled={saving} onClick={() => void saveRecords()} type="button">{saving ? <Spinner /> : '기록 저장'}</button>
              </div>
            </>
          )}
        </section>
      </main>
    </AppShell>
  )
}

function ClassWorkspace({
  session,
  onLogout,
}: {
  session: AuthSession
  onLogout: () => void
}) {
  const { classId } = useParams()
  const location = useLocation()
  const navigate = useNavigate()
  const state = location.state as
    | { classRoom?: ClassRoom; school?: SchoolInfo }
    | undefined
  const classRoom = state?.classRoom
  const school = state?.school
  const [students, setStudents] = useState<Student[]>([])
  const [loadingStudents, setLoadingStudents] = useState(true)
  const [studentError, setStudentError] = useState('')
  const [studentPage, setStudentPage] = useState(1)
  const [studentPageSize, setStudentPageSize] = useState(10)
  const [studentTotal, setStudentTotal] = useState(0)
  const [studentTotalPages, setStudentTotalPages] = useState(0)
  const [studentModal, setStudentModal] = useState(false)
  const [editingStudent, setEditingStudent] = useState<Student | null>(null)

  const loadStudents = useCallback(async (requestedPage = studentPage) => {
    if (!classRoom) return
    setLoadingStudents(true)
    setStudentError('')
    try {
      const result = await getStudents(classRoom.id, requestedPage, studentPageSize)
      setStudents(result.items)
      setStudentPage(result.page)
      setStudentTotal(result.total)
      setStudentTotalPages(result.totalPages)
    } catch (error) {
      setStudentError(messageFromError(error, '학생 목록을 불러오지 못했습니다.'))
    } finally {
      setLoadingStudents(false)
    }
  }, [classRoom, studentPage, studentPageSize])

  useEffect(() => {
    void loadStudents()
  }, [loadStudents])

  if (!classRoom || String(classRoom.id) !== classId) {
    return <Navigate to="/classes" replace />
  }

  const displayedStudentCount =
    loadingStudents || studentError ? classRoom.studentCount : studentTotal
  const pageWindowSize = 5
  const firstPageInWindow = Math.max(
    1,
    Math.min(studentPage - Math.floor(pageWindowSize / 2), studentTotalPages - pageWindowSize + 1),
  )
  const pageNumbers = Array.from(
    { length: Math.min(pageWindowSize, studentTotalPages) },
    (_, index) => firstPageInWindow + index,
  )

  const handleUpload = async (file?: File) => {
    if (!file) return
    setLoadingStudents(true)
    setStudentError('')
    try {
      await uploadStudents(classRoom.id, file)
      await loadStudents(1)
    } catch (error) {
      setStudentError(messageFromError(error, '학생 파일 등록에 실패했습니다.'))
    } finally {
      setLoadingStudents(false)
    }
  }

  const handleDeleteStudent = async (student: Student) => {
    if (!window.confirm(`${student.name} 학생을 이 반에서 삭제할까요?`)) return
    setStudentError('')
    try {
      await deleteStudent(classRoom.id, student.id)
      await loadStudents(students.length === 1 ? Math.max(1, studentPage - 1) : studentPage)
    } catch (error) {
      setStudentError(messageFromError(error, '학생 삭제에 실패했습니다.'))
    }
  }

  return (
    <AppShell session={session} onLogout={onLogout}>
      <main className="page">
        <button
          className="back-button"
          onClick={() => navigate('/classes')}
          type="button"
        >
          <ArrowLeft aria-hidden="true" /> 학교와 반
        </button>
        <div className="workspace-heading">
          <div className="class-icon large">
            <Users aria-hidden="true" />
          </div>
          <div>
            <span>{school?.name ?? '학교 미지정'}</span>
            <h1>{classRoom.className}</h1>
            <p>
              {classRoom.year}년 {semesterLabel(classRoom.semester)} · 학생{' '}
              {displayedStudentCount}명
            </p>
          </div>
        </div>
        <div className="workspace-actions">
          <button className="secondary-button" onClick={() => navigate(`/statistics?classId=${classRoom.id}`)} type="button">
            <BarChart3 aria-hidden="true" /> 통계 보기
          </button>
        </div>
        <section className="student-section">
          <div className="student-section-heading">
            <div>
              <p className="eyebrow">학생 관리</p>
              <h2>학생 목록</h2>
            </div>
            <div className="student-actions">
              <button className="secondary-button" onClick={() => { void downloadStudentTemplate().catch((error) => setStudentError(messageFromError(error, '양식 파일을 내려받지 못했습니다.'))) }} type="button">양식 다운로드</button>
              <label className="secondary-button file-button">CSV/엑셀 등록<input accept=".csv,.xlsx" onChange={(event) => { void handleUpload(event.target.files?.[0]); event.currentTarget.value = '' }} type="file" /></label>
              <button className="primary-button" onClick={() => setStudentModal(true)} type="button"><Plus aria-hidden="true" /> 학생 추가</button>
            </div>
          </div>
          <div className="student-help-row">
            <p className="student-help">양식 파일은 이름, 성별, 학생번호, 학생연락처, 보호자 이름·연락처·관계를 열 순서대로 작성해주세요.</p>
            <label className="student-page-size">
              <span>표시 수</span>
              <select onChange={(event) => { setStudentPageSize(Number(event.target.value)); setStudentPage(1) }} value={studentPageSize}>
                <option value={10}>10명</option>
                <option value={20}>20명</option>
                <option value={30}>30명</option>
              </select>
            </label>
          </div>
          {studentError && <Feedback message={studentError} />}
          {loadingStudents ? <LoadingState /> : students.length === 0 ? (
            <EmptyState description="학생을 한 명씩 추가하거나 CSV·엑셀 양식으로 한 번에 등록할 수 있습니다." icon={<Users aria-hidden="true" />} title="등록된 학생이 없습니다" />
          ) : (
            <>
              <div className="student-list">
                {students.map((student) => (
                  <article className="student-row" key={student.id}>
                    <strong>{student.studentNo ? `${student.studentNo}번 ` : ''}{student.name}</strong>
                    <span>{[student.gender, student.studentPhone].filter(Boolean).join(' · ') || '학생 연락처 없음'}</span>
                    <small>{student.parentName ? `${student.parentRelationship || '보호자'} ${student.parentName} · ${student.parentPhone}` : '보호자 정보 없음'}</small>
                    <div className="student-row-actions">
                      <button aria-label={`${student.name} 학생 수정`} className="icon-button bordered" onClick={() => setEditingStudent(student)} title="학생 수정" type="button"><Pencil aria-hidden="true" /></button>
                      <button aria-label={`${student.name} 학생 삭제`} className="icon-button bordered danger" onClick={() => void handleDeleteStudent(student)} title="학생 삭제" type="button"><Trash2 aria-hidden="true" /></button>
                    </div>
                  </article>
                ))}
              </div>
              <div className="student-pagination">
                <div className="student-pagination-meta">
                  <span className="student-page-status">총 {studentTotal}명</span>
                </div>
                <div className="student-page-actions">
                  <button aria-label="첫 페이지" className="icon-button bordered" disabled={studentPage <= 1} onClick={() => void loadStudents(1)} title="첫 페이지" type="button"><ChevronsLeft aria-hidden="true" /></button>
                  <button aria-label="이전 페이지" className="icon-button bordered" disabled={studentPage <= 1} onClick={() => void loadStudents(studentPage - 1)} title="이전 페이지" type="button"><ChevronLeft aria-hidden="true" /></button>
                  {pageNumbers.map((page) => <button aria-current={page === studentPage ? 'page' : undefined} className={`page-number ${page === studentPage ? 'active' : ''}`} key={page} onClick={() => void loadStudents(page)} type="button">{page}</button>)}
                  <button aria-label="다음 페이지" className="icon-button bordered" disabled={studentPage >= studentTotalPages} onClick={() => void loadStudents(studentPage + 1)} title="다음 페이지" type="button"><ChevronRight aria-hidden="true" /></button>
                  <button aria-label="마지막 페이지" className="icon-button bordered" disabled={studentPage >= studentTotalPages} onClick={() => void loadStudents(studentTotalPages)} title="마지막 페이지" type="button"><ChevronsRight aria-hidden="true" /></button>
                </div>
              </div>
            </>
          )}
        </section>
        {studentModal && <StudentModal classId={classRoom.id} onClose={() => setStudentModal(false)} onCreated={() => { setStudentModal(false); void loadStudents(1) }} />}
        {editingStudent && <StudentModal classId={classRoom.id} onClose={() => setEditingStudent(null)} onCreated={() => { setEditingStudent(null); void loadStudents(studentPage) }} student={editingStudent} />}
      </main>
    </AppShell>
  )
}

function StudentModal({
  classId,
  onClose,
  onCreated,
  student,
}: {
  classId: number
  onClose: () => void
  onCreated: (student: Student) => void
  student?: Student
}) {
  const [name, setName] = useState(student?.name ?? '')
  const [gender, setGender] = useState(student?.gender ?? '')
  const [studentNo, setStudentNo] = useState(student?.studentNo?.toString() ?? '')
  const [studentPhone, setStudentPhone] = useState(student?.studentPhone ?? '')
  const [parentName, setParentName] = useState(student?.parentName ?? '')
  const [parentPhone, setParentPhone] = useState(student?.parentPhone ?? '')
  const [relationship, setRelationship] = useState(student?.parentRelationship ?? '')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')

  const handleSubmit = async (event: FormEvent) => {
    event.preventDefault()
    const studentName = name.trim()
    const studentPhoneValue = studentPhone.trim()
    const guardianName = parentName.trim()
    const guardianPhone = parentPhone.trim()
    if (!studentName || !NAME_PATTERN.test(studentName)) {
      setError('학생 이름은 한글 또는 영문만 입력해주세요.')
      return
    }
    if (studentPhoneValue && !MOBILE_PHONE_PATTERN.test(studentPhoneValue)) {
      setError('학생 연락처는 010-0000-0000 형식으로 입력해주세요.')
      return
    }
    if ((guardianName && !guardianPhone) || (!guardianName && guardianPhone)) {
      setError('보호자 이름과 연락처를 함께 입력해주세요.')
      return
    }
    if (guardianName && !NAME_PATTERN.test(guardianName)) {
      setError('보호자 이름은 한글 또는 영문만 입력해주세요.')
      return
    }
    if (guardianPhone && !MOBILE_PHONE_PATTERN.test(guardianPhone)) {
      setError('보호자 연락처는 010-0000-0000 형식으로 입력해주세요.')
      return
    }
    const parsedNo = studentNo.trim() ? Number(studentNo) : undefined
    if (parsedNo !== undefined && (!Number.isInteger(parsedNo) || parsedNo < 1)) {
      setError('학생 번호를 확인해주세요.')
      return
    }
    setLoading(true)
    setError('')
    try {
      const input = { classId, name: studentName, gender, studentNo: parsedNo, studentPhone: studentPhoneValue, parentName: guardianName, parentPhone: guardianPhone, parentRelationship: relationship.trim() }
      onCreated(student ? await updateStudent({ ...input, id: student.id }) : await createStudent(input))
    } catch (submitError) {
      setError(messageFromError(submitError, student ? '학생 수정에 실패했습니다.' : '학생 등록에 실패했습니다.'))
    } finally {
      setLoading(false)
    }
  }

  return (
    <Modal onClose={onClose} title={student ? '학생 수정' : '학생 추가'}>
      <form className="modal-form" onSubmit={handleSubmit}>
        <div className="form-grid"><NameField autoFocus label="학생 이름" name="studentName" onChange={setName} value={name} /><label className="field"><span>성별 (선택)</span><select onChange={(event) => setGender(event.target.value)} value={gender}><option value="">선택 안 함</option><option value="남">남</option><option value="여">여</option></select></label></div>
        <div className="form-grid"><NumberField label="학생 번호 (선택)" min="1" name="studentNo" onChange={setStudentNo} value={studentNo} /><PhoneField label="학생 연락처 (선택)" name="studentPhone" onChange={setStudentPhone} value={studentPhone} /></div>
        <div className="form-grid"><NameField label="보호자 이름 (선택)" name="parentName" onChange={setParentName} value={parentName} /><PhoneField label="보호자 연락처 (선택)" name="parentPhone" onChange={setParentPhone} value={parentPhone} /></div>
        <label className="field">
          <span>학생과의 관계 (선택)</span>
          <select onChange={(event) => setRelationship(event.target.value)} value={relationship}>
            <option value="">선택 안 함</option>
            <option value="부(父)">부(父)</option>
            <option value="모(母)">모(母)</option>
            <option value="조부(祖父)">조부(祖父)</option>
            <option value="조모(祖母)">조모(祖母)</option>
            <option value="형(兄)">형(兄)</option>
            <option value="누나(姉)">누나(姉)</option>
            <option value="기타">기타</option>
          </select>
        </label>
        {error && <Feedback message={error} />}
        <ModalActions loading={loading} onClose={onClose} submitLabel={student ? '학생 수정' : '학생 등록'} />
      </form>
    </Modal>
  )
}

function Modal({
  title,
  onClose,
  children,
}: {
  title: string
  onClose: () => void
  children: React.ReactNode
}) {
  useEffect(() => {
    const handleKey = (event: KeyboardEvent) => {
      if (event.key === 'Escape') onClose()
    }
    window.addEventListener('keydown', handleKey)
    return () => window.removeEventListener('keydown', handleKey)
  }, [onClose])

  return (
    <div className="modal-backdrop" onMouseDown={onClose} role="presentation">
      <section
        aria-labelledby="modal-title"
        aria-modal="true"
        className="modal"
        onMouseDown={(event) => event.stopPropagation()}
        role="dialog"
      >
        <header className="modal-header">
          <h2 id="modal-title">{title}</h2>
          <button
            aria-label="닫기"
            className="icon-button"
            onClick={onClose}
            type="button"
          >
            <X aria-hidden="true" />
          </button>
        </header>
        {children}
      </section>
    </div>
  )
}

function FormHeading({
  eyebrow,
  title,
  description,
}: {
  eyebrow: string
  title: string
  description: string
}) {
  return (
    <div className="form-heading">
      <p className="eyebrow">{eyebrow}</p>
      <h2>{title}</h2>
      <p>{description}</p>
    </div>
  )
}

function Field({
  label,
  name,
  type = 'text',
  value,
  onChange,
  ...inputProps
}: {
  label: string
  name: string
  type?: string
  value: string
  onChange: (value: string) => void
} & Omit<
  React.InputHTMLAttributes<HTMLInputElement>,
  'name' | 'type' | 'value' | 'onChange'
>) {
  return (
    <label className="field">
      <span>{label}</span>
      <input
        {...inputProps}
        name={name}
        onChange={(event) => onChange(event.target.value)}
        type={type}
        value={value}
      />
    </label>
  )
}

function NumberField({
  onChange,
  ...inputProps
}: Omit<
  React.ComponentProps<typeof Field>,
  'type' | 'onChange'
> & {
  onChange: (value: string) => void
}) {
  return (
    <Field
      {...inputProps}
      inputMode="numeric"
      onChange={(value) => onChange(value.replace(/\D/g, ''))}
      pattern="[0-9]*"
      type="text"
    />
  )
}

function NameField({
  onChange,
  ...inputProps
}: React.ComponentProps<typeof Field>) {
  return (
    <Field
      {...inputProps}
      onChange={(value) => onChange(value.replace(/[^가-힣a-zA-Z\s]/g, ''))}
      pattern="[가-힣a-zA-Z ]+"
    />
  )
}

function PhoneField({
  onChange,
  ...inputProps
}: Omit<React.ComponentProps<typeof Field>, 'type' | 'onChange'> & {
  onChange: (value: string) => void
}) {
  return (
    <Field
      {...inputProps}
      inputMode="numeric"
      maxLength={13}
      onChange={(value) => onChange(formatMobilePhone(value))}
      pattern="010-[0-9]{4}-[0-9]{4}"
      placeholder="010-0000-0000"
      type="tel"
    />
  )
}

function formatMobilePhone(value: string) {
  const digits = value.replace(/\D/g, '').slice(0, 11)
  if (digits.length <= 3) return digits
  if (digits.length <= 7) return `${digits.slice(0, 3)}-${digits.slice(3)}`
  return `${digits.slice(0, 3)}-${digits.slice(3, 7)}-${digits.slice(7)}`
}

function ModalActions({
  loading,
  onClose,
  submitLabel,
}: {
  loading: boolean
  onClose: () => void
  submitLabel: string
}) {
  return (
    <div className="modal-actions">
      <button className="secondary-button" onClick={onClose} type="button">
        취소
      </button>
      <button className="primary-button" disabled={loading} type="submit">
        {loading ? <Spinner /> : submitLabel}
      </button>
    </div>
  )
}

function Summary({ label, value }: { label: string; value: number }) {
  return (
    <div>
      <span>{label}</span>
      <strong>{value}</strong>
    </div>
  )
}

function Meta({ label, value }: { label: string; value: string }) {
  return (
    <div>
      <dt>{label}</dt>
      <dd>{value}</dd>
    </div>
  )
}

function Feedback({
  message,
  success = false,
}: {
  message: string
  success?: boolean
}) {
  return (
    <p className={`feedback ${success ? 'success' : 'error'}`} role="status">
      {message}
    </p>
  )
}

function Spinner() {
  return <span aria-label="처리 중" className="spinner" role="status" />
}

function LoadingState() {
  return (
    <div className="loading-state">
      <Spinner />
      <span>학교와 반 정보를 불러오는 중입니다.</span>
    </div>
  )
}

function ErrorState({
  error,
  onRetry,
}: {
  error: string
  onRetry: () => void
}) {
  return (
    <div className="error-state">
      <strong>정보를 불러오지 못했습니다.</strong>
      <span>{error}</span>
      <button className="secondary-button" onClick={onRetry} type="button">
        <RefreshCw aria-hidden="true" /> 다시 시도
      </button>
    </div>
  )
}

function EmptyState({
  title,
  description,
  icon,
  action,
  onAction,
}: {
  title: string
  description: string
  icon: React.ReactNode
  action?: string
  onAction?: () => void
}) {
  return (
    <div className="empty-state">
      <div className="empty-icon">{icon}</div>
      <strong>{title}</strong>
      <p>{description}</p>
      {action && onAction && (
        <button className="primary-button" onClick={onAction} type="button">
          <Plus aria-hidden="true" /> {action}
        </button>
      )}
    </div>
  )
}

function messageFromError(error: unknown, fallback: string) {
  if (error instanceof ApiError) return error.message
  if (error instanceof Error && error.message) return error.message
  return fallback
}

function roleLabel(role: string) {
  if (role === 'ADMIN') return '관리자'
  if (role === 'TEACHER') return '선생님'
  return '일반 사용자'
}

function semesterLabel(semester: string) {
  return semester.endsWith('학기') ? semester : `${semester}학기`
}

export default App
