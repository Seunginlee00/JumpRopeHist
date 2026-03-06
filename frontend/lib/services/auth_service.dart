import 'dart:convert';
import 'package:http/http.dart' as http;
import 'package:encrypt/encrypt.dart' as encrypt;
import 'package:pointycastle/asymmetric/api.dart';
import 'package:shared_preferences/shared_preferences.dart';

class AuthService {
  // Use 10.0.2.2 for Android emulator, or localhost for iOS simulator / Chrome
  final String baseUrl = 'http://127.0.0.1:1010/api/auth';

  // 1. Get RSA Public Key from backend
  Future<String?> getPublicKey() async {
    try {
      final response = await http.get(Uri.parse('$baseUrl/public-key'));
      if (response.statusCode == 200) {
        final data = jsonDecode(response.body);
        return data['data']['publicKey'];
      }
      return null;
    } catch (e) {
      print('Failed to get public key: $e');
      return null;
    }
  }

  // 2. Encrypt password using the RSA Public Key
  String encryptPassword(String plainPassword, String publicKeyPEM) {
    final parser = encrypt.RSAKeyParser();
    final RSAPublicKey rsaPublicKey = parser.parse(publicKeyPEM) as RSAPublicKey;
    
    final encrypter = encrypt.Encrypter(encrypt.RSA(publicKey: rsaPublicKey));
    final encrypted = encrypter.encrypt(plainPassword);
    
    return encrypted.base64;
  }

  // 3. Login using encrypted password
  Future<bool> login(String loginId, String plainPassword) async {
    try {
      // Step A: Fetch public key
      final publicKey = await getPublicKey();
      if (publicKey == null) return false;

      // Step B: Encrypt password
      final encryptedPassword = encryptPassword(plainPassword, publicKey);

      // Step C: Send login request
      final response = await http.post(
        Uri.parse('$baseUrl/login'),
        headers: {'Content-Type': 'application/json'},
        body: jsonEncode({
          'loginId': loginId,
          'password': encryptedPassword,
        }),
      );

      if (response.statusCode == 200) {
        final data = jsonDecode(response.body);
        final token = data['data']['token'];
        
        // Save token to local storage
        final prefs = await SharedPreferences.getInstance();
        await prefs.setString('jwt_token', token);
        return true;
      }
      return false;
    } catch (e) {
      print('Login error: $e');
      return false;
    }
  }

  // 4. Register
  Future<bool> register({
    required String loginId,
    required String name,
    required String userRole,
    required String plainPassword,
  }) async {
    try {
      final publicKey = await getPublicKey();
      if (publicKey == null) return false;

      final encryptedPassword = encryptPassword(plainPassword, publicKey);

      final response = await http.post(
        Uri.parse('$baseUrl/register'),
        headers: {'Content-Type': 'application/json'},
        body: jsonEncode({
          'loginId': loginId,
          'name': name,
          'userRole': userRole,
          'password': encryptedPassword,
        }),
      );

      return response.statusCode == 200 || response.statusCode == 201;
    } catch (e) {
      print('Register error: $e');
      return false;
    }
  }
}
