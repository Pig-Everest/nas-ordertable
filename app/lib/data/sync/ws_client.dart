import 'dart:async';
import 'dart:convert';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:web_socket_channel/web_socket_channel.dart';
import '../../core/config.dart';

final wsClientProvider = Provider<WsClient>((ref) {
  return WsClient();
});

class WsClient {
  WebSocketChannel? _channel;
  Timer? _pingTimer;
  int _reconnectDelay = 5;
  bool _shouldReconnect = false;

  final _changeController = StreamController<void>.broadcast();
  Stream<void> get onChange => _changeController.stream;

  void connect({String? token}) {
    _shouldReconnect = true;
    _doConnect(token: token);
  }

  void _doConnect({String? token}) {
    try {
      final t = token ?? '';
      final uri = Uri.parse('${AppConfig.wsUrl}?token=$t');
      _channel = WebSocketChannel.connect(uri);

      _channel!.stream.listen(
        (data) {
          try {
            final msg = jsonDecode(data as String);
            if (msg['type'] == 'change') {
              _changeController.add(null);
            }
          } catch (_) {}
        },
        onDone: () {
          if (_shouldReconnect) {
            _reconnect();
          }
        },
        onError: (_) {
          if (_shouldReconnect) {
            _reconnect();
          }
        },
      );

      _reconnectDelay = 5;
      _startPing();
    } catch (e) {
      if (_shouldReconnect) {
        _reconnect();
      }
    }
  }

  void _startPing() {
    _pingTimer?.cancel();
    _pingTimer = Timer.periodic(const Duration(seconds: 30), (_) {
      try {
        _channel?.sink.add(jsonEncode({'type': 'ping'}));
      } catch (_) {}
    });
  }

  void _reconnect() {
    _pingTimer?.cancel();
    Future.delayed(Duration(seconds: _reconnectDelay), () {
      if (_shouldReconnect) {
        _doConnect();
        _reconnectDelay = (_reconnectDelay * 2).clamp(5, 60);
      }
    });
  }

  void disconnect() {
    _shouldReconnect = false;
    _pingTimer?.cancel();
    _channel?.sink.close();
    _channel = null;
  }
}
