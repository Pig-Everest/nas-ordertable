import 'dart:async';
import 'dart:convert';
import 'package:dio/dio.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import '../local/storage.dart';
import '../remote/sync_api.dart';
import '../remote/api_client.dart';
import '../../core/config.dart';
import '../../app.dart';
import 'ws_client.dart';

final syncEngineProvider = Provider<SyncEngine>((ref) {
  final dio = ref.watch(apiClientProvider);
  final wsClient = ref.watch(wsClientProvider);
  final storageAsync = ref.watch(localStorageProvider);
  return SyncEngine(storageAsync: storageAsync, syncApi: SyncApi(dio), wsClient: wsClient);
});

class SyncEngine {
  final AsyncValue<LocalStorage> storageAsync;
  final SyncApi syncApi;
  final WsClient wsClient;
  Timer? _timer;

  SyncEngine({required this.storageAsync, required this.syncApi, required this.wsClient});

  LocalStorage get _storage => storageAsync.requireValue;

  Future<void> start() async {
    await sync();
    wsClient.onChange.listen((_) => sync());
    wsClient.connect();
    _timer = Timer.periodic(AppConfig.syncInterval, (_) => sync());
  }

  void stop() {
    _timer?.cancel();
    wsClient.disconnect();
  }

  Future<void> sync() async {
    try {
      await push();
      await pull();
    } catch (e) {
      print('[Sync] Error: $e');
    }
  }

  Future<void> push() async {
    final ops = await _storage.getPendingOps();
    if (ops.isEmpty) return;

    final operations = ops.map((op) => {
      'entity_type': op['entity_type'],
      'entity_id': op['entity_id'],
      'operation': op['operation'],
      'payload': op['payload'],
      'client_timestamp': op['created_at'],
    }).toList();

    try {
      final result = await syncApi.push(operations);
      final results = result['results'] as List<dynamic>;
      for (final r in results) {
        final entityId = r['entity_id'] as String;
        final status = r['status'] as String;
        if (status == 'applied') {
          final idx = ops.indexWhere((o) => o['entity_id'] == entityId);
          if (idx >= 0) await _storage.removePendingOp(idx);
        }
      }
    } on DioException catch (e) {
      if (e.response?.statusCode == 401) print('[Sync] Auth error');
    }
  }

  Future<void> pull() async {
    final cursorStr = await _storage.getSyncState('last_sync_cursor');
    final cursor = int.tryParse(cursorStr ?? '0') ?? 0;

    try {
      final result = await syncApi.pull(cursor: cursor, limit: AppConfig.syncPullLimit);
      final changes = result['changes'] as List<dynamic>;
      final nextCursor = result['next_cursor'] as int;
      final hasMore = result['has_more'] as bool;

      for (final change in changes) {
        final entityType = change['entity_type'] as String;
        final entityId = change['entity_id'] as String;
        final operation = change['operation'] as String;
        final payload = change['payload'];

        final data = payload is String ? jsonDecode(payload) as Map<String, dynamic> : payload as Map<String, dynamic>;

        if (entityType == 'table') {
          if (operation == 'delete') {
            await _storage.deleteTable(entityId);
          } else if (data.isNotEmpty) {
            await _storage.upsertTable(data);
          }
        } else if (entityType == 'task') {
          if (operation == 'delete') {
            await _storage.deleteTask(entityId);
          } else if (data.isNotEmpty) {
            // Ensure table_id is set
            data['table_id'] ??= data['tableId'];
            await _storage.upsertTask(data);
          }
        }
      }

      await _storage.setSyncState('last_sync_cursor', nextCursor.toString());
      await _storage.setSyncState('last_sync_at', DateTime.now().millisecondsSinceEpoch.toString());

      if (hasMore) await pull();
    } on DioException catch (_) {}
  }

  Future<void> triggerSync() => sync();
}
