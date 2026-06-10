import 'dart:convert';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import '../remote/table_api.dart';
import '../remote/api_client.dart';
import '../local/storage.dart';
import '../../app.dart';

final tableRepositoryProvider = Provider<TableRepository>((ref) {
  final dio = ref.watch(apiClientProvider);
  final storageAsync = ref.watch(localStorageProvider);
  return TableRepository(tableApi: TableApi(dio), storageAsync: storageAsync);
});

class TableRepository {
  final TableApi tableApi;
  final AsyncValue<LocalStorage> storageAsync;

  TableRepository({required this.tableApi, required this.storageAsync});

  LocalStorage get _storage => storageAsync.requireValue;

  Future<List<Map<String, dynamic>>> list({String? date, bool? archived}) async {
    try {
      final remote = await tableApi.list(date: date, archived: archived);
      final tables = (remote['tables'] as List<dynamic>).cast<Map<String, dynamic>>();
      // Save locally
      for (final t in tables) {
        await _storage.upsertTable(t);
      }
      return tables;
    } catch (_) {
      var tables = await _storage.getTables();
      if (date != null) {
        tables = tables.where((t) => t['table_date'] == date).toList();
      }
      return tables;
    }
  }

  Future<Map<String, dynamic>> create(Map<String, dynamic> data) async {
    final now = DateTime.now().millisecondsSinceEpoch;
    final result = await tableApi.create(data);
    result['task_count'] = 0;
    result['completed_count'] = 0;
    await _storage.upsertTable(result);

    await _storage.addPendingOp({
      'entity_type': 'table',
      'entity_id': result['id'],
      'operation': 'create',
      'payload': jsonEncode(result),
      'created_at': now,
    });

    return result;
  }

  Future<Map<String, dynamic>> getById(String id) async {
    try {
      final result = await tableApi.getById(id);
      await _storage.upsertTable(result);
      // Save tasks
      if (result['tasks'] != null) {
        final tasks = (result['tasks'] as List<dynamic>).cast<Map<String, dynamic>>();
        await _storage.saveTasks(id, tasks);
      }
      return result;
    } catch (_) {
      final tables = await _storage.getTables();
      final table = tables.firstWhere((t) => t['id'] == id, orElse: () => <String, dynamic>{});
      if (table.isNotEmpty) {
        final tasks = await _storage.getTasks(id);
        table['tasks'] = tasks;
      }
      return table;
    }
  }

  Future<void> update(String id, Map<String, dynamic> data) async {
    final now = DateTime.now().millisecondsSinceEpoch;
    await tableApi.update(id, data);
    // Reload updated table
    final updated = await tableApi.getById(id);
    await _storage.upsertTable(updated);

    await _storage.addPendingOp({
      'entity_type': 'table',
      'entity_id': id,
      'operation': 'update',
      'payload': jsonEncode(data),
      'created_at': now,
    });
  }

  Future<void> delete(String id) async {
    await tableApi.delete(id);
    await _storage.deleteTable(id);
    await _storage.addPendingOp({
      'entity_type': 'table',
      'entity_id': id,
      'operation': 'delete',
      'payload': jsonEncode({'id': id}),
      'created_at': DateTime.now().millisecondsSinceEpoch,
    });
  }

  Future<void> share(String tableId, String username, String permission) async {
    await tableApi.share(tableId, username, permission);
  }

  Future<void> unshare(String tableId, String userId) async {
    await tableApi.unshare(tableId, userId);
  }
}
