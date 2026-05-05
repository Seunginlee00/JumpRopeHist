import 'dart:convert';

import 'package:http/http.dart' as http;
import 'package:shared_preferences/shared_preferences.dart';

class SchoolService {
  final String baseUrl = 'http://127.0.0.1:1010/api/v1';

  Future<String?> _getToken() async {
    final prefs = await SharedPreferences.getInstance();
    return prefs.getString('jwt_token');
  }

  Future<List<Map<String, dynamic>>> getSchools() async {
    final token = await _getToken();
    if (token == null || token.isEmpty) {
      return [];
    }

    final response = await http.get(
      Uri.parse('$baseUrl/schools'),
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
        .map((school) => {
              'id': school['idx'],
              'name': school['name'] ?? '',
              'address': school['address'] ?? '',
            })
        .toList();
  }

  Future<Map<String, dynamic>?> createSchool({
    required String name,
    required String address,
  }) async {
    final token = await _getToken();
    if (token == null || token.isEmpty) {
      return null;
    }

    final response = await http.post(
      Uri.parse('$baseUrl/schools'),
      headers: {
        'Content-Type': 'application/json',
        'Authorization': 'Bearer $token',
      },
      body: jsonEncode({
        'name': name,
        'address': address,
      }),
    );

    if (response.statusCode != 200 && response.statusCode != 201) {
      return null;
    }

    final decoded = jsonDecode(response.body) as Map<String, dynamic>;
    final data = decoded['data'];
    if (data is! Map<String, dynamic>) {
      return null;
    }

    return {
      'id': data['idx'],
      'name': data['name'] ?? '',
      'address': data['address'] ?? '',
    };
  }
}
