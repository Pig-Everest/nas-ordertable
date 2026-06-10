import 'package:dio/dio.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:shared_preferences/shared_preferences.dart';
import '../../core/config.dart';

final apiClientProvider = Provider<Dio>((ref) {
  final dio = Dio(BaseOptions(
    baseUrl: AppConfig.apiUrl,
    connectTimeout: const Duration(seconds: 10),
    receiveTimeout: const Duration(seconds: 10),
    headers: {'Content-Type': 'application/json'},
  ));

  // Log interceptor
  dio.interceptors.add(LogInterceptor(
    requestBody: true,
    responseBody: true,
    logPrint: (o) => print('[API] $o'),
  ));

  // Auth interceptor — attach access token to every request
  dio.interceptors.add(AuthInterceptor());

  return dio;
});

/// Interceptor that reads the access token from SharedPreferences and
/// attaches it as a Bearer token to every outgoing request.
class AuthInterceptor extends Interceptor {
  @override
  void onRequest(RequestOptions options, RequestInterceptorHandler handler) async {
    try {
      final prefs = await SharedPreferences.getInstance();
      final token = prefs.getString('access_token');
      if (token != null && token.isNotEmpty) {
        options.headers['Authorization'] = 'Bearer $token';
      }
    } catch (_) {
      // If SharedPreferences fails, proceed without token
    }
    handler.next(options);
  }

  @override
  void onError(DioException err, ErrorInterceptorHandler handler) async {
    // If we get a 401, try to refresh the token once
    if (err.response?.statusCode == 401) {
      try {
        final prefs = await SharedPreferences.getInstance();
        final refreshToken = prefs.getString('refresh_token');
        if (refreshToken != null && refreshToken.isNotEmpty) {
          // Call refresh endpoint directly (without the interceptor to avoid loops)
          final refreshDio = Dio(BaseOptions(
            baseUrl: AppConfig.apiUrl,
            connectTimeout: const Duration(seconds: 10),
            headers: {'Content-Type': 'application/json'},
          ));
          final res = await refreshDio.post('/auth/refresh', data: {
            'refresh_token': refreshToken,
          });
          final data = res.data['data'] as Map<String, dynamic>;
          final newToken = data['access_token'] as String;
          final newRefresh = data['refresh_token'] as String;
          await prefs.setString('access_token', newToken);
          await prefs.setString('refresh_token', newRefresh);

          // Retry the original request with the new token
          final opts = err.requestOptions;
          opts.headers['Authorization'] = 'Bearer $newToken';
          final response = await refreshDio.fetch(opts);
          return handler.resolve(response);
        }
      } catch (_) {
        // Refresh failed — proceed to the error handler
      }
    }
    handler.next(err);
  }
}
