import { useCallback, useEffect, useMemo, useState } from 'react'
import type { FormEvent } from 'react'
import {
  ArrowLeft,
  BarChart3,
  BookOpenCheck,
  Building2,
  ChevronRight,
  ClipboardList,
  LogOut,
  Menu,
  Plus,
  RefreshCw,
  School,
  Search,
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
  getClasses,
  getMySchools,
  getSchools,
  login,
  register,
} from './lib/api'
import {
  clearSession,
  getSession,
  saveSession,
  type AuthSession,
} from './lib/session'
import type { ClassRoom, SchoolInfo } from './types'
import './App.css'

type AuthMode = 'login' | 'register' | 'password'

function App() {
  const [session, setSession] = useState<AuthSession | null>(() => getSession())

  const handleLogin = (nextSession: AuthSession) => {
    saveSession(nextSession)
    setSession(nextSession)
  }

  const handleLogout = () => {
    clearSession()
    setSession(null)
  }

  return (
    <Routes>
      <Route
        path="/login"
        element={
          session ? (
            <Navigate to="/classes" replace />
          ) : (
            <AuthPage onLogin={handleLogin} />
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

function AuthPage({ onLogin }: { onLogin: (session: AuthSession) => void }) {
  const [mode, setMode] = useState<AuthMode>('login')
  const [loading, setLoading] = useState(false)
  const [message, setMessage] = useState('')
  const [success, setSuccess] = useState(false)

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
          <div className="brand-mark">
            <BookOpenCheck aria-hidden="true" />
          </div>
          <div>
            <strong>JumpRopeHist</strong>
            <span>줄넘기 기록부</span>
          </div>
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
          <span className="nav-disabled">
            <ClipboardList aria-hidden="true" /> 기록 관리 <small>준비 중</small>
          </span>
          <span className="nav-disabled">
            <BarChart3 aria-hidden="true" /> 통계 <small>준비 중</small>
          </span>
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
          <strong>JumpRopeHist</strong>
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
  const [classNumber, setClassNumber] = useState('1')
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
    if (!classNumber.trim() || !year.trim()) {
      setError('반과 학년도를 입력해주세요.')
      return
    }
    setLoading(true)
    setError('')
    try {
      onCreated(
        await createClass({
          schoolId,
          className: `${grade}학년 ${classNumber.trim()}반`,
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
        <div className="form-grid">
          <Field
            label="학년"
            min="1"
            name="grade"
            onChange={setGrade}
            type="number"
            value={grade}
          />
          <Field
            label="반"
            name="classNumber"
            onChange={setClassNumber}
            placeholder="예: 2"
            value={classNumber}
          />
        </div>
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
        <div className="generated-name">
          생성될 반 이름 <strong>{grade}학년 {classNumber || '-'}반</strong>
        </div>
        {error && <Feedback message={error} />}
        <ModalActions loading={loading} onClose={onClose} submitLabel="반 추가" />
      </form>
    </Modal>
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

  if (!classRoom || String(classRoom.id) !== classId) {
    return <Navigate to="/classes" replace />
  }

  const menuItems = [
    {
      title: '학생 목록',
      description: '반 학생을 등록하고 관리합니다.',
      icon: Users,
    },
    {
      title: '기록 입력',
      description: '학생별 줄넘기 수행 횟수를 입력합니다.',
      icon: ClipboardList,
    },
    {
      title: '통계',
      description: '학생과 반의 기록 변화를 확인합니다.',
      icon: BarChart3,
    },
  ]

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
              {classRoom.studentCount}명
            </p>
          </div>
        </div>
        <section className="workspace-grid">
          {menuItems.map((item) => {
            const Icon = item.icon
            return (
            <button className="workspace-action" key={item.title} type="button">
              <div><Icon aria-hidden="true" /></div>
              <span>
                <strong>{item.title}</strong>
                <small>{item.description}</small>
              </span>
              <ChevronRight aria-hidden="true" />
            </button>
            )
          })}
        </section>
        <EmptyState
          description="학생과 기록 기능은 다음 이전 단계에서 이 반에 연결됩니다."
          icon={<ClipboardList aria-hidden="true" />}
          title="아직 등록된 기록이 없습니다"
        />
      </main>
    </AppShell>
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
