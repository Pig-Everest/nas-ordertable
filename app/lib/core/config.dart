class AppConfig {
  // Server configuration
  // For web, use relative paths if served from same origin
  // For Android emulator, use 10.0.2.2
  // For Android device & Windows, use the actual NAS domain or IP
  static String get baseUrl {
    // Use custom URL if set (via Settings), otherwise default to localhost:8080.
    // On web, when the app is served from the same origin as the backend
    // (e.g. behind nginx), set the custom URL to empty string in Settings.
    return _customBaseUrl ?? 'http://localhost:8080';
  }

  static String? _customBaseUrl;

  static void setCustomBaseUrl(String url) {
    _customBaseUrl = url;
  }

  static String get apiUrl => '$baseUrl/api/v1';
  static String get wsUrl {
    final wsBase = baseUrl.replaceFirst('http', 'ws');
    return '$wsBase/ws';
  }

  // Sync configuration
  static const int syncPullLimit = 500;
  static const Duration syncInterval = Duration(seconds: 30);
  static const Duration wsReconnectDelay = Duration(seconds: 5);
}
