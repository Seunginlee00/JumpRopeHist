import 'dart:convert';

import 'package:http/http.dart' as http;
import 'package:shared_preferences/shared_preferences.dart';

class ClassService {
  final String baseUrl = 'http://127.0.0.1:1010/api/v1';

  Future<String?> _getToken() async {
    final prefs = await SharedPreferences.getInstance();
    return prefs.getString('jwt_token');
  }

  Future<List<Map<String, dynamic>>> getMyClasses() async {
    final token = await _getToken();
    if (token == null || token.isEmpty) {
      return [];
    }

    final response = await http.get(
      Uri.parse('$baseUrl/classes'),
      headers: {
        'Content-Type': 'application/json',
        'Authorization': 'Bearer $token',
      },
    );

    if (response.statusCode != 200) {
      return [];
    }

    final decoded = jsonDecode(response.body) as Map<String, dynamic>;
    final data = decoded['data'];
    if (data is! List) {
      return [];
    }

    return data
        .whereType<Map<String, dynamic>>()
        .map((classData) => {
              'id': classData['idx'],
              'school_id': classData['school_id'],
              'class_name': classData['class_name'] ?? '',
              'grade': classData['grade'] ?? 0,
              'year': classData['year'] ?? '',
              'semester': classData['semester'] ?? '',
              'studentCount': classData['student_count'] ?? 0,
            })
        .toList();
  }

  Future<bool> createClass({
    required int schoolId,
    required String className,
    required int grade,
    required String year,
    required String semester,
  }) async {
    final token = await _getToken();
    if (token == null || token.isEmpty) {
      return false;
    }

    final response = await http.post(
      Uri.parse('$baseUrl/classes'),
      headers: {
        'Content-Type': 'application/json',
        'Authorization': 'Bearer $token',
      },
      body: jsonEncode({
        'school_id': schoolId,
        'class_name': className,
        'grade': grade,
        'year': year,
        'semester': semester,
      }),
    );

    return response.statusCode == 200 || response.statusCode == 201;
  }
}
