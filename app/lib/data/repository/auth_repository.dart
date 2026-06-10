import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:shared_preferences/shared_preferences.dart';
import '../remote/auth_api.dart';
import '../remote/api_client.dart';
import '../local/storage.dart';
import '../../app.dart';

final authRepositoryProvider = Provider<AuthRepository>((ref) {
  final dio = ref.watch(apiClientProvider);
  final storageAsync = ref.watch(localStorageProvider);
  return AuthRepository(authApi: AuthApi(dio), storageAsync: storageAsync);
});

class AuthRepository {
  final AuthApi authApi;
  final AsyncValue<LocalStorage> storageAsync;

  AuthRepository({required this.authApi, required this.storageAsync});

  LocalStorage get _storage => storageAsync.requireValue;

  Future<Map<String, dynamic>> register(String username, String password, String displayName) async {
    final data = await authApi.register(username, password, displayName);
    final user = data['user'] as Map<String, dynamic>;
    await _storage.saveUser(user);
    return data;
  }

  Future<Map<String, dynamic>> login(String username, String password) async {
    final data = await authApi.login(username, password);
    final user = data['user'] as Map<String, dynamic>;

    final prefs = await SharedPreferences.getInstance();
    await prefs.setString('access_token', data['access_token'] as String);
    await prefs.setString('refresh_token', data['refresh_token'] as String);

    await _storage.saveUser(user);
    return data;
  }

  Future<void> logout() async {
    final prefs = await SharedPreferences.getInstance();
    final refreshToken = prefs.getString('refresh_token');
    if (refreshToken != null) {
      try { await authApi.logout(refreshToken); } catch (_) {}
    }
    await prefs.remove('access_token');
    await prefs.remove('refresh_token');
    await _storage.removeUser();
  }

  Future<String?> getAccessToken() async {
    final prefs = await SharedPreferences.getInstance();
    return prefs.getString('access_token');
  }

  Future<String?> getRefreshToken() async {
    final prefs = await SharedPreferences.getInstance();
    return prefs.getString('refresh_token');
  }

  Future<bool> tryAutoLogin() async {
    final token = await getRefreshToken();
    if (token == null) return false;
    try {
      final data = await authApi.refresh(token);
      final prefs = await SharedPreferences.getInstance();
      await prefs.setString('access_token', data['access_token'] as String);
      await prefs.setString('refresh_token', data['refresh_token'] as String);
      return true;
    } catch (_) {
      return false;
    }
  }
}
