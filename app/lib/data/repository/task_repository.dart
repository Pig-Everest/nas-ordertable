import 'dart:convert';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import '../remote/task_api.dart';
import '../remote/api_client.dart';
import '../local/storage.dart';
import '../../app.dart';

final taskRepositoryProvider = Provider<TaskRepository>((ref) {
  final dio = ref.watch(apiClientProvider);
  final storageAsync = ref.watch(localStorageProvider);
  return TaskRepository(taskApi: TaskApi(dio), storageAsync: storageAsync);
});

class TaskRepository {
  final TaskApi taskApi;
  final AsyncValue<LocalStorage> storageAsync;

  TaskRepository({required this.taskApi, required this.storageAsync});

  LocalStorage get _storage => storageAsync.requireValue;

  Future<List<Map<String, dynamic>>> listByTable(String tableId) async {
    try {
      final remote = await taskApi.listByTable(tableId);
      final tasks = (remote['tasks'] as List<dynamic>).cast<Map<String, dynamic>>();
      await _storage.saveTasks(tableId, tasks);
      return tasks;
    } catch (_) {
      return _storage.getTasks(tableId);
    }
  }

  Future<Map<String, dynamic>> create(String tableId, Map<String, dynamic> data) async {
    final now = DateTime.now().millisecondsSinceEpoch;
    final result = await taskApi.create(tableId, data);
    await _storage.upsertTask(result);
    await _storage.addPendingOp({
      'entity_type': 'task',
      'entity_id': result['id'],
      'operation': 'create',
      'payload': jsonEncode(result),
      'created_at': now,
    });
    return result;
  }

  Future<Map<String, dynamic>> update(String id, Map<String, dynamic> data) async {
    final now = DateTime.now().millisecondsSinceEpoch;
    final result = await taskApi.update(id, data);
    // Update locally: find and upsert
    final tables = await _storage.getTables();
    for (final table in tables) {
      final tasks = await _storage.getTasks(table['id']);
      final idx = tasks.indexWhere((t) => t['id'] == id);
      if (idx >= 0) {
        tasks[idx] = {...tasks[idx], ...result};
        await _storage.saveTasks(table['id'], tasks);
        break;
      }
    }
    await _storage.addPendingOp({
      'entity_type': 'task',
      'entity_id': id,
      'operation': 'update',
      'payload': jsonEncode(data),
      'created_at': now,
    });
    return result;
  }

  Future<void> delete(String id) async {
    await taskApi.delete(id);
    await _storage.deleteTask(id);
    await _storage.addPendingOp({
      'entity_type': 'task',
      'entity_id': id,
      'operation': 'delete',
      'payload': jsonEncode({'id': id}),
      'created_at': DateTime.now().millisecondsSinceEpoch,
    });
  }

  Future<void> reorder(String tableId, List<Map<String, dynamic>> tasks) async {
    await taskApi.reorder({'table_id': tableId, 'tasks': tasks});
    // Update local sort orders
    final localTasks = await _storage.getTasks(tableId);
    for (final t in tasks) {
      final idx = localTasks.indexWhere((lt) => lt['id'] == t['id']);
      if (idx >= 0) {
        localTasks[idx]['sort_order'] = t['sort_order'];
      }
    }
    await _storage.saveTasks(tableId, localTasks);
  }

  Future<List<Map<String, dynamic>>> watchTasks(String tableId) async {
    return _storage.getTasks(tableId);
  }
}
