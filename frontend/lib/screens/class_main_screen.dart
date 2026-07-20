import 'package:flutter/material.dart';

class ClassMainScreen extends StatefulWidget {
  final Map<String, dynamic> classData;

  const ClassMainScreen({super.key, required this.classData});

  @override
  State<ClassMainScreen> createState() => _ClassMainScreenState();
}

class _ClassMainScreenState extends State<ClassMainScreen> {
  int _currentIndex = 0;
  bool _showStudentStats = false;
  String _selectedPeriod = '최근 4주';
  String _selectedType = '2단 뛰기';
  String _selectedStudent = '김하늘';

  // 통계 API가 준비되기 전까지 화면 흐름을 검증하기 위한 예시 데이터입니다.
  static const _students = [
    _StudentStat('김하늘', 76, 12, [48, 52, 58, 64, 76]),
    _StudentStat('이준서', 68, 8, [45, 49, 55, 60, 68]),
    _StudentStat('박서윤', 61, -2, [52, 58, 63, 60, 61]),
    _StudentStat('최민재', 55, 6, [38, 41, 48, 52, 55]),
  ];

  String get _className {
    final className = widget.classData['class_name'] as String?;
    if (className != null && className.isNotEmpty) {
      return className;
    }

    final grade = widget.classData['grade'] ?? 0;
    return '$grade학년 반';
  }

  int get _studentCount => widget.classData['studentCount'] ?? 0;

  String get _schoolName => widget.classData['school_name'] ?? '학교 미지정';

  @override
  Widget build(BuildContext context) {
    final pages = [
      _buildHomePage(),
      _buildStudentListPage(),
      _buildRecordPage(),
      _buildStatsPage(),
    ];

    return Scaffold(
      appBar: AppBar(
        title: Text(_className),
        backgroundColor: Theme.of(context).colorScheme.inversePrimary,
      ),
      body: pages[_currentIndex],
      bottomNavigationBar: NavigationBar(
        selectedIndex: _currentIndex,
        onDestinationSelected: (index) {
          setState(() => _currentIndex = index);
        },
        destinations: const [
          NavigationDestination(
            icon: Icon(Icons.home_outlined),
            selectedIcon: Icon(Icons.home),
            label: '홈',
          ),
          NavigationDestination(
            icon: Icon(Icons.people_outline),
            selectedIcon: Icon(Icons.people),
            label: '학생',
          ),
          NavigationDestination(
            icon: Icon(Icons.edit_note_outlined),
            selectedIcon: Icon(Icons.edit_note),
            label: '기록',
          ),
          NavigationDestination(
            icon: Icon(Icons.bar_chart_outlined),
            selectedIcon: Icon(Icons.bar_chart),
            label: '통계',
          ),
        ],
      ),
    );
  }

  // ── 홈 탭 ──
  Widget _buildHomePage() {
    return SingleChildScrollView(
      padding: const EdgeInsets.all(16),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          // 반 정보 카드
          Card(
            child: Padding(
              padding: const EdgeInsets.all(20),
              child: Row(
                children: [
                  Container(
                    width: 60,
                    height: 60,
                    decoration: BoxDecoration(
                      color: Theme.of(context).colorScheme.primaryContainer,
                      borderRadius: BorderRadius.circular(16),
                    ),
                    child: const Icon(Icons.school, size: 32),
                  ),
                  const SizedBox(width: 16),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(
                          _className,
                          style: const TextStyle(
                            fontSize: 22,
                            fontWeight: FontWeight.bold,
                          ),
                        ),
                        const SizedBox(height: 4),
                        Text(
                          '학생 $_studentCount명',
                          style: TextStyle(
                            fontSize: 15,
                            color: Colors.grey[600],
                          ),
                        ),
                        const SizedBox(height: 2),
                        Text(
                          _schoolName,
                          style: TextStyle(
                            fontSize: 14,
                            color: Colors.grey[600],
                          ),
                        ),
                      ],
                    ),
                  ),
                ],
              ),
            ),
          ),
          const SizedBox(height: 20),

          // 빠른 메뉴
          const Text(
            '빠른 메뉴',
            style: TextStyle(fontSize: 18, fontWeight: FontWeight.bold),
          ),
          const SizedBox(height: 12),
          Row(
            children: [
              Expanded(
                child: _buildMenuCard(
                  icon: Icons.people,
                  label: '학생 목록',
                  color: Colors.blue,
                  onTap: () => setState(() => _currentIndex = 1),
                ),
              ),
              const SizedBox(width: 12),
              Expanded(
                child: _buildMenuCard(
                  icon: Icons.add_chart,
                  label: '기록 입력',
                  color: Colors.green,
                  onTap: () => setState(() => _currentIndex = 2),
                ),
              ),
            ],
          ),
          const SizedBox(height: 12),
          Row(
            children: [
              Expanded(
                child: _buildMenuCard(
                  icon: Icons.list_alt,
                  label: '기록 현황',
                  color: Colors.orange,
                  onTap: () => setState(() => _currentIndex = 2),
                ),
              ),
              const SizedBox(width: 12),
              Expanded(
                child: _buildMenuCard(
                  icon: Icons.bar_chart,
                  label: '통계',
                  color: Colors.purple,
                  onTap: () => setState(() => _currentIndex = 3),
                ),
              ),
            ],
          ),
          const SizedBox(height: 24),

          // 최근 기록
          const Text(
            '최근 기록',
            style: TextStyle(fontSize: 18, fontWeight: FontWeight.bold),
          ),
          const SizedBox(height: 12),
          _buildRecentRecordPlaceholder(),
        ],
      ),
    );
  }

  Widget _buildMenuCard({
    required IconData icon,
    required String label,
    required Color color,
    required VoidCallback onTap,
  }) {
    return Card(
      elevation: 1,
      child: InkWell(
        borderRadius: BorderRadius.circular(12),
        onTap: onTap,
        child: Padding(
          padding: const EdgeInsets.symmetric(vertical: 24),
          child: Column(
            children: [
              Container(
                width: 48,
                height: 48,
                decoration: BoxDecoration(
                  color: color.withValues(alpha: 0.1),
                  borderRadius: BorderRadius.circular(12),
                ),
                child: Icon(icon, color: color, size: 28),
              ),
              const SizedBox(height: 8),
              Text(
                label,
                style: const TextStyle(
                  fontSize: 14,
                  fontWeight: FontWeight.w600,
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }

  Widget _buildRecentRecordPlaceholder() {
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(24),
        child: Center(
          child: Column(
            children: [
              Icon(Icons.history, size: 48, color: Colors.grey[400]),
              const SizedBox(height: 8),
              Text(
                '아직 기록이 없습니다',
                style: TextStyle(color: Colors.grey[600]),
              ),
            ],
          ),
        ),
      ),
    );
  }

  // ── 학생 목록 탭 ──
  Widget _buildStudentListPage() {
    return Center(
      child: Column(
        mainAxisAlignment: MainAxisAlignment.center,
        children: [
          Icon(Icons.people_outline, size: 80, color: Colors.grey[400]),
          const SizedBox(height: 16),
          Text(
            '학생 목록',
            style: TextStyle(fontSize: 18, color: Colors.grey[600]),
          ),
          const SizedBox(height: 8),
          Text(
            '학생 관리 기능이 곧 추가됩니다',
            style: TextStyle(fontSize: 14, color: Colors.grey[500]),
          ),
        ],
      ),
    );
  }

  // ── 기록 탭 ──
  Widget _buildRecordPage() {
    return Center(
      child: Column(
        mainAxisAlignment: MainAxisAlignment.center,
        children: [
          Icon(Icons.edit_note, size: 80, color: Colors.grey[400]),
          const SizedBox(height: 16),
          Text(
            '줄넘기 기록',
            style: TextStyle(fontSize: 18, color: Colors.grey[600]),
          ),
          const SizedBox(height: 8),
          Text(
            '기록 입력 기능이 곧 추가됩니다',
            style: TextStyle(fontSize: 14, color: Colors.grey[500]),
          ),
        ],
      ),
    );
  }

  // ── 통계 탭 ──
  Widget _buildStatsPage() {
    final selectedStudent = _students.firstWhere(
      (student) => student.name == _selectedStudent,
    );

    return SafeArea(
      top: false,
      child: ListView(
        padding: const EdgeInsets.fromLTRB(16, 20, 16, 32),
        children: [
          const Text(
            '기록 통계',
            style: TextStyle(fontSize: 26, fontWeight: FontWeight.w800),
          ),
          const SizedBox(height: 4),
          Text(
            '기간과 종목을 선택해 성장 흐름을 확인하세요.',
            style: TextStyle(color: Colors.grey[600]),
          ),
          const SizedBox(height: 18),
          _buildStatsFilters(),
          const SizedBox(height: 20),
          SegmentedButton<bool>(
            segments: const [
              ButtonSegment(
                value: false,
                icon: Icon(Icons.groups_outlined),
                label: Text('반 전체'),
              ),
              ButtonSegment(
                value: true,
                icon: Icon(Icons.person_outline),
                label: Text('학생별'),
              ),
            ],
            selected: {_showStudentStats},
            onSelectionChanged: (selected) {
              setState(() => _showStudentStats = selected.first);
            },
          ),
          const SizedBox(height: 24),
          if (_showStudentStats)
            _buildStudentStats(selectedStudent)
          else
            _buildClassStats(),
          const SizedBox(height: 14),
          Center(
            child: Text(
              '현재는 예시 데이터입니다. 통계 API 연동 후 실제 기록으로 표시됩니다.',
              textAlign: TextAlign.center,
              style: TextStyle(fontSize: 12, color: Colors.grey[500]),
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildStatsFilters() {
    return Row(
      children: [
        Expanded(
          child: _buildFilterDropdown(
            icon: Icons.calendar_today_outlined,
            value: _selectedPeriod,
            items: const ['최근 4주', '최근 3개월', '이번 학기'],
            onChanged: (value) => setState(() => _selectedPeriod = value!),
          ),
        ),
        const SizedBox(width: 10),
        Expanded(
          child: _buildFilterDropdown(
            icon: Icons.sports_gymnastics_outlined,
            value: _selectedType,
            items: const ['2단 뛰기', '1단 뛰기', '번갈아 뛰기'],
            onChanged: (value) => setState(() => _selectedType = value!),
          ),
        ),
      ],
    );
  }

  Widget _buildFilterDropdown({
    required IconData icon,
    required String value,
    required List<String> items,
    required ValueChanged<String?> onChanged,
  }) {
    return DropdownButtonFormField<String>(
      value: value,
      isExpanded: true,
      decoration: InputDecoration(
        isDense: true,
        prefixIcon: Icon(icon, size: 19),
        filled: true,
        fillColor: Theme.of(context).colorScheme.surfaceContainerLowest,
        border: OutlineInputBorder(
          borderRadius: BorderRadius.circular(12),
          borderSide: BorderSide(color: Colors.grey.shade300),
        ),
      ),
      items: items.map((item) => DropdownMenuItem(value: item, child: Text(item))).toList(),
      onChanged: onChanged,
    );
  }

  Widget _buildClassStats() {
    const classTrend = [39, 42, 45, 49, 53];
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        _buildSummaryCards([
          _SummaryMetric('반 평균', '53회', '지난 기간보다 7회 증가', Icons.insights_outlined),
          _SummaryMetric('최고 기록', '76회', '김하늘', Icons.emoji_events_outlined),
          _SummaryMetric('기록 학생', '18 / 22명', '출석 기준', Icons.fact_check_outlined),
        ]),
        const SizedBox(height: 24),
        _buildTrendCard(
          title: '반 평균 추이',
          subtitle: '매주 기록한 학생의 평균 횟수',
          values: classTrend,
          labels: const ['1주', '2주', '3주', '4주', '이번 주'],
          accent: Theme.of(context).colorScheme.primary,
        ),
        const SizedBox(height: 24),
        const Text('이번 기간 순위', style: TextStyle(fontSize: 18, fontWeight: FontWeight.bold)),
        const SizedBox(height: 10),
        ..._students.asMap().entries.map(
          (entry) => _buildRankingRow(entry.key + 1, entry.value),
        ),
        const SizedBox(height: 24),
        _buildNoticeCard(),
      ],
    );
  }

  Widget _buildStudentStats(_StudentStat student) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        DropdownButtonFormField<String>(
          value: _selectedStudent,
          decoration: const InputDecoration(
            labelText: '학생 선택',
            prefixIcon: Icon(Icons.person_outline),
            border: OutlineInputBorder(),
          ),
          items: _students
              .map((item) => DropdownMenuItem(value: item.name, child: Text(item.name)))
              .toList(),
          onChanged: (value) => setState(() => _selectedStudent = value!),
        ),
        const SizedBox(height: 18),
        Container(
          padding: const EdgeInsets.all(18),
          decoration: BoxDecoration(
            color: Theme.of(context).colorScheme.primaryContainer,
            borderRadius: BorderRadius.circular(18),
          ),
          child: Row(
            children: [
              CircleAvatar(
                radius: 27,
                backgroundColor: Theme.of(context).colorScheme.primary,
                child: Text(student.name.substring(0, 1), style: const TextStyle(color: Colors.white, fontSize: 22, fontWeight: FontWeight.bold)),
              ),
              const SizedBox(width: 14),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(student.name, style: const TextStyle(fontSize: 20, fontWeight: FontWeight.bold)),
                    const SizedBox(height: 3),
                    Text('반 평균보다 ${student.best - 53 >= 0 ? '+' : ''}${student.best - 53}회', style: TextStyle(color: Theme.of(context).colorScheme.onPrimaryContainer)),
                  ],
                ),
              ),
            ],
          ),
        ),
        const SizedBox(height: 18),
        _buildSummaryCards([
          _SummaryMetric('최고 기록', '${student.best}회', '이번 기간', Icons.emoji_events_outlined),
          _SummaryMetric('변화', '${student.change >= 0 ? '+' : ''}${student.change}회', '첫 기록 대비', Icons.trending_up_outlined),
        ]),
        const SizedBox(height: 24),
        _buildTrendCard(
          title: '${student.name}의 기록 추이',
          subtitle: '기록일 기준 횟수',
          values: student.history,
          labels: const ['1회', '2회', '3회', '4회', '최근'],
          accent: Theme.of(context).colorScheme.tertiary,
        ),
      ],
    );
  }

  Widget _buildSummaryCards(List<_SummaryMetric> metrics) {
    return Row(
      children: metrics.map((metric) {
        return Expanded(
          child: Container(
            margin: EdgeInsets.only(right: metric == metrics.last ? 0 : 8),
            padding: const EdgeInsets.all(12),
            decoration: BoxDecoration(
              color: Theme.of(context).colorScheme.surfaceContainerLowest,
              borderRadius: BorderRadius.circular(14),
              border: Border.all(color: Colors.grey.shade200),
            ),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Icon(metric.icon, size: 18, color: Theme.of(context).colorScheme.primary),
                const SizedBox(height: 12),
                Text(metric.label, style: TextStyle(fontSize: 12, color: Colors.grey[600])),
                const SizedBox(height: 3),
                Text(metric.value, style: const TextStyle(fontSize: 17, fontWeight: FontWeight.w800)),
                const SizedBox(height: 3),
                Text(metric.detail, maxLines: 1, overflow: TextOverflow.ellipsis, style: TextStyle(fontSize: 11, color: Colors.grey[600])),
              ],
            ),
          ),
        );
      }).toList(),
    );
  }

  Widget _buildTrendCard({
    required String title,
    required String subtitle,
    required List<int> values,
    required List<String> labels,
    required Color accent,
  }) {
    final maxValue = values.reduce((a, b) => a > b ? a : b).toDouble();
    return Container(
      padding: const EdgeInsets.all(18),
      decoration: BoxDecoration(
        color: Theme.of(context).colorScheme.surfaceContainerLowest,
        borderRadius: BorderRadius.circular(18),
        border: Border.all(color: Colors.grey.shade200),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(title, style: const TextStyle(fontSize: 17, fontWeight: FontWeight.bold)),
          const SizedBox(height: 3),
          Text(subtitle, style: TextStyle(fontSize: 13, color: Colors.grey[600])),
          const SizedBox(height: 22),
          SizedBox(
            height: 145,
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.end,
              children: List.generate(values.length, (index) {
                final ratio = values[index] / maxValue;
                return Expanded(
                  child: Padding(
                    padding: EdgeInsets.only(right: index == values.length - 1 ? 0 : 8),
                    child: Column(
                      mainAxisAlignment: MainAxisAlignment.end,
                      children: [
                        Text('${values[index]}', style: const TextStyle(fontSize: 12, fontWeight: FontWeight.w700)),
                        const SizedBox(height: 6),
                        Expanded(
                          child: Align(
                            alignment: Alignment.bottomCenter,
                            child: FractionallySizedBox(
                              heightFactor: ratio,
                              widthFactor: 1,
                              child: DecoratedBox(
                                decoration: BoxDecoration(color: accent.withValues(alpha: index == values.length - 1 ? 1 : .45), borderRadius: const BorderRadius.vertical(top: Radius.circular(6))),
                              ),
                            ),
                          ),
                        ),
                        const SizedBox(height: 7),
                        Text(labels[index], style: TextStyle(fontSize: 10, color: Colors.grey[600])),
                      ],
                    ),
                  ),
                );
              }),
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildRankingRow(int rank, _StudentStat student) {
    final isPositive = student.change >= 0;
    return Container(
      margin: const EdgeInsets.only(bottom: 8),
      padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 12),
      decoration: BoxDecoration(color: Theme.of(context).colorScheme.surfaceContainerLowest, borderRadius: BorderRadius.circular(14), border: Border.all(color: Colors.grey.shade200)),
      child: Row(
        children: [
          SizedBox(width: 28, child: Text('$rank', style: TextStyle(fontSize: 16, fontWeight: FontWeight.bold, color: rank == 1 ? Colors.amber.shade800 : Colors.grey[600]))),
          CircleAvatar(radius: 17, child: Text(student.name.substring(0, 1))),
          const SizedBox(width: 12),
          Expanded(child: Text(student.name, style: const TextStyle(fontWeight: FontWeight.w600))),
          Text('${student.best}회', style: const TextStyle(fontWeight: FontWeight.bold)),
          const SizedBox(width: 10),
          Text('${isPositive ? '+' : ''}${student.change}', style: TextStyle(fontWeight: FontWeight.bold, color: isPositive ? Colors.teal : Colors.orange)),
        ],
      ),
    );
  }

  Widget _buildNoticeCard() {
    return Container(
      padding: const EdgeInsets.all(16),
      decoration: BoxDecoration(color: Colors.amber.shade50, borderRadius: BorderRadius.circular(16), border: Border.all(color: Colors.amber.shade100)),
      child: const Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Icon(Icons.info_outline, color: Colors.amber),
          SizedBox(width: 10),
          Expanded(child: Text('최근 2주간 기록이 없는 학생이 4명 있습니다. 출석 또는 기록 여부를 확인해 보세요.', style: TextStyle(height: 1.4))),
        ],
      ),
    );
  }
}

class _StudentStat {
  final String name;
  final int best;
  final int change;
  final List<int> history;

  const _StudentStat(this.name, this.best, this.change, this.history);
}

class _SummaryMetric {
  final String label;
  final String value;
  final String detail;
  final IconData icon;

  const _SummaryMetric(this.label, this.value, this.detail, this.icon);
}
