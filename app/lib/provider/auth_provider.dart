import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:shared_preferences/shared_preferences.dart';
import '../data/repository/auth_repository.dart';

enum AuthState { unknown, authenticated, unauthenticated }

final authStateProvider = StateNotifierProvider<AuthNotifier, AsyncValue<AuthState>>((ref) {
  final repo = ref.watch(authRepositoryProvider);
  return AuthNotifier(repo);
});

class AuthNotifier extends StateNotifier<AsyncValue<AuthState>> {
  final AuthRepository _repo;

  AuthNotifier(this._repo) : super(const AsyncValue.loading()) {
    checkAuth();
  }

  Future<void> checkAuth() async {
    try {
      final prefs = await SharedPreferences.getInstance();
      final token = prefs.getString('access_token');
      if (token != null && token.isNotEmpty) {
        // Validate the token by calling /auth/me.
        // This may trigger the auth interceptor's 401 -> refresh flow automatically.
        try {
          await _repo.authApi.me();
          if (!mounted) return;
          state = const AsyncValue.data(AuthState.authenticated);
          return;
        } catch (_) {
          // Token invalid and refresh also failed — clear stale tokens and go to login.
          await prefs.remove('access_token');
          await prefs.remove('refresh_token');
        }
      }
      if (!mounted) return;
      state = const AsyncValue.data(AuthState.unauthenticated);
    } catch (e) {
      if (!mounted) return;
      state = AsyncValue.data(AuthState.unauthenticated);
    }
  }

  Future<void> login(String username, String password) async {
    state = const AsyncValue.loading();
    try {
      await _repo.login(username, password);
      state = const AsyncValue.data(AuthState.authenticated);
    } catch (e) {
      state = AsyncValue.data(AuthState.unauthenticated);
      rethrow;
    }
  }

  Future<void> register(String username, String password, String displayName) async {
    state = const AsyncValue.loading();
    try {
      await _repo.register(username, password, displayName);
      // After register, auto login
      await _repo.login(username, password);
      state = const AsyncValue.data(AuthState.authenticated);
    } catch (e) {
      state = AsyncValue.data(AuthState.unauthenticated);
      rethrow;
    }
  }

  Future<void> logout() async {
    await _repo.logout();
    state = const AsyncValue.data(AuthState.unauthenticated);
  }
}
