import 'package:dio/dio.dart';

class AuthApi {
  final Dio _dio;

  AuthApi(this._dio);

  Future<Map<String, dynamic>> register(String username, String password, String displayName) async {
    final res = await _dio.post('/auth/register', data: {
      'username': username,
      'password': password,
      'display_name': displayName,
    });
    return res.data['data'];
  }

  Future<Map<String, dynamic>> login(String username, String password) async {
    final res = await _dio.post('/auth/login', data: {
      'username': username,
      'password': password,
    });
    return res.data['data'];
  }

  Future<Map<String, dynamic>> refresh(String refreshToken) async {
    final res = await _dio.post('/auth/refresh', data: {
      'refresh_token': refreshToken,
    });
    return res.data['data'];
  }

  Future<void> logout(String refreshToken) async {
    await _dio.post('/auth/logout', data: {
      'refresh_token': refreshToken,
    });
  }

  Future<Map<String, dynamic>> me() async {
    final res = await _dio.get('/auth/me');
    return res.data['data'];
  }
}
