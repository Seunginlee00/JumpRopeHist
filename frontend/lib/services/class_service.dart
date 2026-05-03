import 'package:shared_preferences/shared_preferences.dart';

class ClassService {
  // ignore: unused_field
  final String baseUrl = 'http://127.0.0.1:1010/api/v1';

  Future<String?> _getToken() async {
    final prefs = await SharedPreferences.getInstance();
    return prefs.getString('jwt_token');
  }

  /// 내 반 목록 가져오기
  /// TODO: 백엔드에 선생님별 반 목록 API가 추가되면 연결
  /// 현재는 더미 데이터 반환
  Future<List<Map<String, dynamic>>> getMyClasses() async {
    // TODO: 실제 API 연결
    // final token = await _getToken();
    // final headers = {
    //   'Content-Type': 'application/json',
    //   'Authorization': 'Bearer $token',
    // };
    // final response = await http.get(
    //   Uri.parse('$baseUrl/classes'),
    //   headers: headers,
    // );

    // 더미 데이터
    await Future.delayed(const Duration(milliseconds: 500));
    return [
      {
        'id': 1,
        'year': '2026',
        'semester': '1',
        'grade': 3,
        'class': 2,
        'studentCount': 28,
      },
      {
        'id': 2,
        'year': '2026',
        'semester': '1',
        'grade': 4,
        'class': 1,
        'studentCount': 30,
      },
    ];
  }
}
