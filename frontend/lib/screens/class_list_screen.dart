import 'package:flutter/material.dart';

import '../services/class_service.dart';
import '../services/school_service.dart';
import 'class_main_screen.dart';

class ClassListScreen extends StatefulWidget {
  const ClassListScreen({super.key});

  @override
  State<ClassListScreen> createState() => _ClassListScreenState();
}

class _ClassListScreenState extends State<ClassListScreen>
    with SingleTickerProviderStateMixin {
  final ClassService _classService = ClassService();
  final SchoolService _schoolService = SchoolService();
  final TextEditingController _schoolNameController = TextEditingController();
  final TextEditingController _schoolAddressController = TextEditingController();

  late final TabController _tabController;

  List<Map<String, dynamic>> _classes = [];
  List<Map<String, dynamic>> _schools = [];
  int? _selectedSchoolId;
  bool _isLoading = true;
  bool _isSavingSchool = false;

  @override
  void initState() {
    super.initState();
    _tabController = TabController(length: 2, vsync: this);
    _loadData();
  }

  Future<void> _loadData() async {
    setState(() => _isLoading = true);

    final results = await Future.wait([
      _schoolService.getSchools(),
      _classService.getMyClasses(),
    ]);

    final schools = results[0];
    final classes = results[1];

    setState(() {
      _schools = schools;
      _classes = _attachSchoolNames(classes, schools);
      if (_selectedSchoolId != null &&
          !_schools.any((school) => school['id'] == _selectedSchoolId)) {
        _selectedSchoolId = null;
      }
      _isLoading = false;
    });
  }

  List<Map<String, dynamic>> _attachSchoolNames(
    List<Map<String, dynamic>> classes,
    List<Map<String, dynamic>> schools,
  ) {
    return classes.map((classData) {
      Map<String, dynamic>? matchedSchool;
      for (final school in schools) {
        if (school['id'] == classData['school_id']) {
          matchedSchool = school;
          break;
        }
      }

      return {
        ...classData,
        'school_name': matchedSchool?['name'] ?? '학교 미지정',
      };
    }).toList();
  }

  List<Map<String, dynamic>> get _visibleClasses {
    if (_selectedSchoolId == null) {
      return _classes;
    }

    return _classes
        .where((classData) => classData['school_id'] == _selectedSchoolId)
        .toList();
  }

  Future<void> _handleCreateSchool() async {
    final name = _schoolNameController.text.trim();
    final address = _schoolAddressController.text.trim();

    if (name.isEmpty) {
      _showMessage('학교 이름을 입력해주세요.');
      return;
    }

    setState(() => _isSavingSchool = true);

    final school = await _schoolService.createSchool(
      name: name,
      address: address,
    );

    if (!mounted) return;

    setState(() => _isSavingSchool = false);

    if (school == null) {
      _showMessage('학교 추가에 실패했습니다.');
      return;
    }

    _schoolNameController.clear();
    _schoolAddressController.clear();

    setState(() {
      _selectedSchoolId = school['id'] as int?;
    });
    await _loadData();

    if (!mounted) return;
    _showMessage('학교를 추가했습니다.');
    _tabController.animateTo(0);
  }

  void _showMessage(String message) {
    ScaffoldMessenger.of(context).showSnackBar(
      SnackBar(content: Text(message)),
    );
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: const Text('내 학교/반 관리'),
        backgroundColor: Theme.of(context).colorScheme.inversePrimary,
        actions: [
          IconButton(
            tooltip: '로그아웃',
            icon: const Icon(Icons.logout),
            onPressed: () {
              Navigator.of(context).pushReplacementNamed('/login');
            },
          ),
        ],
        bottom: TabBar(
          controller: _tabController,
          tabs: const [
            Tab(icon: Icon(Icons.class_outlined), text: '반 목록'),
            Tab(icon: Icon(Icons.add_business_outlined), text: '학교 추가'),
          ],
        ),
      ),
      body: TabBarView(
        controller: _tabController,
        children: [
          _buildClassesTab(),
          _buildSchoolFormTab(),
        ],
      ),
      floatingActionButton: _buildFloatingActionButton(),
    );
  }

  Widget? _buildFloatingActionButton() {
    return AnimatedBuilder(
      animation: _tabController,
      builder: (context, child) {
        if (_tabController.index != 0) {
          return const SizedBox.shrink();
        }

        return FloatingActionButton(
          onPressed: _showAddClassDialog,
          child: const Icon(Icons.add),
        );
      },
    );
  }

  Widget _buildClassesTab() {
    if (_isLoading) {
      return const Center(child: CircularProgressIndicator());
    }

    return RefreshIndicator(
      onRefresh: _loadData,
      child: ListView(
        padding: const EdgeInsets.all(16),
        children: [
          _buildSchoolFilter(),
          const SizedBox(height: 16),
          if (_schools.isEmpty)
            _buildNoSchoolState()
          else if (_visibleClasses.isEmpty)
            _buildEmptyClassState()
          else
            ..._visibleClasses.map(_buildClassCard),
        ],
      ),
    );
  }

  Widget _buildSchoolFilter() {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Row(
          children: [
            const Expanded(
              child: Text(
                '학교 선택',
                style: TextStyle(fontSize: 18, fontWeight: FontWeight.bold),
              ),
            ),
            TextButton.icon(
              onPressed: () => _tabController.animateTo(1),
              icon: const Icon(Icons.add),
              label: const Text('학교 추가'),
            ),
          ],
        ),
        const SizedBox(height: 8),
        DropdownButtonFormField<int?>(
          value: _selectedSchoolId,
          decoration: const InputDecoration(
            border: OutlineInputBorder(),
            prefixIcon: Icon(Icons.school_outlined),
          ),
          items: [
            const DropdownMenuItem<int?>(
              value: null,
              child: Text('전체 학교'),
            ),
            ..._schools.map(
              (school) => DropdownMenuItem<int?>(
                value: school['id'] as int?,
                child: Text(school['name'] ?? ''),
              ),
            ),
          ],
          onChanged: (value) {
            setState(() => _selectedSchoolId = value);
          },
        ),
      ],
    );
  }

  Widget _buildNoSchoolState() {
    return Padding(
      padding: const EdgeInsets.only(top: 80),
      child: Column(
        children: [
          Icon(Icons.add_business_outlined, size: 80, color: Colors.grey[400]),
          const SizedBox(height: 16),
          Text(
            '등록된 학교가 없습니다',
            style: TextStyle(fontSize: 18, color: Colors.grey[700]),
          ),
          const SizedBox(height: 8),
          Text(
            '학교 추가 탭에서 학교 이름과 주소를 먼저 입력해주세요.',
            textAlign: TextAlign.center,
            style: TextStyle(fontSize: 14, color: Colors.grey[600]),
          ),
          const SizedBox(height: 16),
          FilledButton.icon(
            onPressed: () => _tabController.animateTo(1),
            icon: const Icon(Icons.add),
            label: const Text('학교 추가하기'),
          ),
        ],
      ),
    );
  }

  Widget _buildEmptyClassState() {
    return Padding(
      padding: const EdgeInsets.only(top: 80),
      child: Column(
        children: [
          Icon(Icons.class_outlined, size: 80, color: Colors.grey[400]),
          const SizedBox(height: 16),
          Text(
            '등록된 반이 없습니다',
            style: TextStyle(fontSize: 18, color: Colors.grey[700]),
          ),
          const SizedBox(height: 8),
          Text(
            '+ 버튼을 눌러 선택한 학교에 반을 추가해주세요.',
            textAlign: TextAlign.center,
            style: TextStyle(fontSize: 14, color: Colors.grey[600]),
          ),
        ],
      ),
    );
  }

  Widget _buildClassCard(Map<String, dynamic> classData) {
    final className = classData['class_name'] ?? '이름 없는 반';
    final schoolName = classData['school_name'] ?? '학교 미지정';
    final studentCount = classData['studentCount'] ?? 0;
    final year = classData['year'] ?? '';
    final semester = classData['semester'] ?? '';

    return Card(
      margin: const EdgeInsets.only(bottom: 12),
      elevation: 2,
      child: InkWell(
        borderRadius: BorderRadius.circular(12),
        onTap: () {
          Navigator.push(
            context,
            MaterialPageRoute(
              builder: (context) => ClassMainScreen(classData: classData),
            ),
          );
        },
        child: Padding(
          padding: const EdgeInsets.all(20),
          child: Row(
            children: [
              Container(
                width: 56,
                height: 56,
                decoration: BoxDecoration(
                  color: Theme.of(context).colorScheme.primaryContainer,
                  borderRadius: BorderRadius.circular(12),
                ),
                child: Icon(
                  Icons.class_outlined,
                  color: Theme.of(context).colorScheme.onPrimaryContainer,
                ),
              ),
              const SizedBox(width: 16),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      className,
                      style: const TextStyle(
                        fontSize: 18,
                        fontWeight: FontWeight.bold,
                      ),
                    ),
                    const SizedBox(height: 4),
                    Text(
                      schoolName,
                      style: TextStyle(fontSize: 14, color: Colors.grey[700]),
                    ),
                    const SizedBox(height: 2),
                    Text(
                      '$year년 $semester학기 | 학생 $studentCount명',
                      style: TextStyle(fontSize: 14, color: Colors.grey[600]),
                    ),
                  ],
                ),
              ),
              const Icon(Icons.chevron_right, color: Colors.grey),
            ],
          ),
        ),
      ),
    );
  }

  Widget _buildSchoolFormTab() {
    return SingleChildScrollView(
      padding: const EdgeInsets.all(16),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          const Text(
            '학교 수동 추가',
            style: TextStyle(fontSize: 20, fontWeight: FontWeight.bold),
          ),
          const SizedBox(height: 8),
          Text(
            '지금은 학교 이름과 주소를 직접 입력합니다. 지도 검색은 나중에 연결합니다.',
            style: TextStyle(fontSize: 14, color: Colors.grey[600]),
          ),
          const SizedBox(height: 20),
          TextField(
            controller: _schoolNameController,
            decoration: const InputDecoration(
              labelText: '학교 이름',
              border: OutlineInputBorder(),
              prefixIcon: Icon(Icons.school_outlined),
            ),
          ),
          const SizedBox(height: 12),
          TextField(
            controller: _schoolAddressController,
            decoration: const InputDecoration(
              labelText: '주소',
              border: OutlineInputBorder(),
              prefixIcon: Icon(Icons.location_on_outlined),
            ),
          ),
          const SizedBox(height: 16),
          FilledButton.icon(
            onPressed: _isSavingSchool ? null : _handleCreateSchool,
            icon: _isSavingSchool
                ? const SizedBox(
                    width: 18,
                    height: 18,
                    child: CircularProgressIndicator(strokeWidth: 2),
                  )
                : const Icon(Icons.add),
            label: const Text('학교 추가'),
          ),
          const SizedBox(height: 24),
          const Text(
            '등록된 학교',
            style: TextStyle(fontSize: 18, fontWeight: FontWeight.bold),
          ),
          const SizedBox(height: 8),
          if (_schools.isEmpty)
            Text(
              '아직 등록된 학교가 없습니다.',
              style: TextStyle(color: Colors.grey[600]),
            )
          else
            ..._schools.map(_buildSchoolRow),
        ],
      ),
    );
  }

  Widget _buildSchoolRow(Map<String, dynamic> school) {
    final address = school['address'] ?? '';

    return ListTile(
      contentPadding: EdgeInsets.zero,
      leading: const Icon(Icons.school_outlined),
      title: Text(school['name'] ?? ''),
      subtitle: address.isEmpty ? null : Text(address),
      onTap: () {
        setState(() => _selectedSchoolId = school['id'] as int?);
        _tabController.animateTo(0);
      },
    );
  }

  void _showAddClassDialog() {
    if (_schools.isEmpty) {
      _showMessage('반을 추가하려면 학교를 먼저 추가해주세요.');
      _tabController.animateTo(1);
      return;
    }

    final gradeController = TextEditingController();
    final classController = TextEditingController();
    final yearController = TextEditingController(text: '2026');
    String selectedSemester = '1';
    int? selectedSchoolId = _selectedSchoolId ?? _schools.first['id'] as int?;

    showDialog(
      context: context,
      builder: (dialogContext) => StatefulBuilder(
        builder: (context, setDialogState) {
          return AlertDialog(
            title: const Text('반 추가'),
            content: SingleChildScrollView(
              child: Column(
                mainAxisSize: MainAxisSize.min,
                children: [
                  DropdownButtonFormField<int>(
                    value: selectedSchoolId,
                    decoration: const InputDecoration(
                      labelText: '학교',
                      border: OutlineInputBorder(),
                    ),
                    items: _schools
                        .map(
                          (school) => DropdownMenuItem<int>(
                            value: school['id'] as int?,
                            child: Text(school['name'] ?? ''),
                          ),
                        )
                        .toList(),
                    onChanged: (value) {
                      setDialogState(() => selectedSchoolId = value);
                    },
                  ),
                  const SizedBox(height: 12),
                  TextField(
                    controller: yearController,
                    keyboardType: TextInputType.number,
                    decoration: const InputDecoration(
                      labelText: '연도',
                      border: OutlineInputBorder(),
                    ),
                  ),
                  const SizedBox(height: 12),
                  DropdownButtonFormField<String>(
                    value: selectedSemester,
                    decoration: const InputDecoration(
                      labelText: '학기',
                      border: OutlineInputBorder(),
                    ),
                    items: const [
                      DropdownMenuItem(value: '1', child: Text('1학기')),
                      DropdownMenuItem(value: '2', child: Text('2학기')),
                    ],
                    onChanged: (value) {
                      setDialogState(() => selectedSemester = value ?? '1');
                    },
                  ),
                  const SizedBox(height: 12),
                  TextField(
                    controller: gradeController,
                    keyboardType: TextInputType.number,
                    decoration: const InputDecoration(
                      labelText: '학년',
                      border: OutlineInputBorder(),
                    ),
                  ),
                  const SizedBox(height: 12),
                  TextField(
                    controller: classController,
                    keyboardType: TextInputType.number,
                    decoration: const InputDecoration(
                      labelText: '반',
                      border: OutlineInputBorder(),
                    ),
                  ),
                ],
              ),
            ),
            actions: [
              TextButton(
                onPressed: () => Navigator.pop(dialogContext),
                child: const Text('취소'),
              ),
              FilledButton(
                onPressed: () async {
                  final schoolId = selectedSchoolId;
                  final grade = int.tryParse(gradeController.text.trim());
                  final classNum = int.tryParse(classController.text.trim());
                  final year = yearController.text.trim();

                  if (schoolId == null) {
                    _showMessage('학교를 선택해주세요.');
                    return;
                  }
                  if (grade == null || classNum == null || year.isEmpty) {
                    _showMessage('연도, 학년, 반을 확인해주세요.');
                    return;
                  }

                  final success = await _classService.createClass(
                    schoolId: schoolId,
                    className: '$grade학년 $classNum반',
                    grade: grade,
                    year: year,
                    semester: selectedSemester,
                  );

                  if (!mounted) return;

                  if (!success) {
                    _showMessage('반 추가에 실패했습니다.');
                    return;
                  }

                  Navigator.pop(dialogContext);
                  setState(() => _selectedSchoolId = schoolId);
                  await _loadData();

                  if (!mounted) return;
                  _showMessage('반을 추가했습니다.');
                },
                child: const Text('추가'),
              ),
            ],
          );
        },
      ),
    );
  }

  @override
  void dispose() {
    _tabController.dispose();
    _schoolNameController.dispose();
    _schoolAddressController.dispose();
    super.dispose();
  }
}
