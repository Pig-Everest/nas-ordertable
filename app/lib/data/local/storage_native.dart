import 'dart:convert';
import 'dart:io';
import 'package:path_provider/path_provider.dart';
import 'package:path/path.dart' as p;

/// Simple JSON file-based local storage.
/// Works across all platforms without code generation.
class LocalStorage {
  static LocalStorage? _instance;
  late String _dir;

  LocalStorage._();

  static Future<LocalStorage> getInstance() async {
    if (_instance != null) return _instance!;
    _instance = LocalStorage._();
    final appDir = await getApplicationDocumentsDirectory();
    _instance!._dir = p.join(appDir.path, 'ordertable_data');
    await Directory(_instance!._dir).create(recursive: true);
    return _instance!;
  }

  // -- Users --

  Future<Map<String, dynamic>?> getUser() async {
    final file = File(p.join(_dir, 'user.json'));
    if (!await file.exists()) return null;
    return jsonDecode(await file.readAsString());
  }

  Future<void> saveUser(Map<String, dynamic> user) async {
    await File(p.join(_dir, 'user.json')).writeAsString(jsonEncode(user));
  }

  Future<void> removeUser() async {
    final file = File(p.join(_dir, 'user.json'));
    if (await file.exists()) await file.delete();
  }

  // -- Tables --

  Future<List<Map<String, dynamic>>> getTables() async {
    final file = File(p.join(_dir, 'tables.json'));
    if (!await file.exists()) return [];
    final List data = jsonDecode(await file.readAsString());
    return data.cast<Map<String, dynamic>>();
  }

  Future<void> saveTables(List<Map<String, dynamic>> tables) async {
    await File(p.join(_dir, 'tables.json')).writeAsString(jsonEncode(tables));
  }

  Future<void> upsertTable(Map<String, dynamic> table) async {
    final tables = await getTables();
    final idx = tables.indexWhere((t) => t['id'] == table['id']);
    if (idx >= 0) {
      tables[idx] = table;
    } else {
      tables.add(table);
    }
    await saveTables(tables);
  }

  Future<void> deleteTable(String id) async {
    final tables = await getTables();
    tables.removeWhere((t) => t['id'] == id);
    await saveTables(tables);
    // Also delete associated tasks
    final tasks = await getTasks(id);
    for (final t in tasks) {
      await deleteTask(t['id']);
    }
  }

  // -- Tasks --

  Future<List<Map<String, dynamic>>> getTasks(String tableId) async {
    final file = File(p.join(_dir, 'tasks_$tableId.json'));
    if (!await file.exists()) return [];
    final List data = jsonDecode(await file.readAsString());
    return data.cast<Map<String, dynamic>>();
  }

  Future<void> saveTasks(String tableId, List<Map<String, dynamic>> tasks) async {
    await File(p.join(_dir, 'tasks_$tableId.json')).writeAsString(jsonEncode(tasks));
  }

  Future<void> upsertTask(Map<String, dynamic> task) async {
    final tableId = task['table_id'] as String;
    final tasks = await getTasks(tableId);
    final idx = tasks.indexWhere((t) => t['id'] == task['id']);
    if (idx >= 0) {
      tasks[idx] = task;
    } else {
      tasks.add(task);
    }
    await saveTasks(tableId, tasks);
  }

  Future<void> deleteTask(String id) async {
    // Find the task's table
    final tables = await getTables();
    for (final table in tables) {
      final tasks = await getTasks(table['id']);
      final before = tasks.length;
      tasks.removeWhere((t) => t['id'] == id);
      if (tasks.length != before) {
        await saveTasks(table['id'], tasks);
        return;
      }
    }
  }

  // -- Pending Operations (offline queue) --

  Future<List<Map<String, dynamic>>> getPendingOps() async {
    final file = File(p.join(_dir, 'pending_ops.json'));
    if (!await file.exists()) return [];
    final List data = jsonDecode(await file.readAsString());
    return data.cast<Map<String, dynamic>>();
  }

  Future<void> addPendingOp(Map<String, dynamic> op) async {
    final ops = await getPendingOps();
    ops.add(op);
    await File(p.join(_dir, 'pending_ops.json')).writeAsString(jsonEncode(ops));
  }

  Future<void> removePendingOp(int index) async {
    final ops = await getPendingOps();
    if (index < ops.length) {
      ops.removeAt(index);
      await File(p.join(_dir, 'pending_ops.json')).writeAsString(jsonEncode(ops));
    }
  }

  Future<void> clearPendingOps() async {
    await File(p.join(_dir, 'pending_ops.json')).writeAsString('[]');
  }

  Future<int> getPendingCount() async {
    final ops = await getPendingOps();
    return ops.length;
  }

  // -- Sync State --

  Future<String?> getSyncState(String key) async {
    final file = File(p.join(_dir, 'sync_state.json'));
    if (!await file.exists()) return null;
    final data = jsonDecode(await file.readAsString());
    return data[key]?.toString();
  }

  Future<void> setSyncState(String key, String value) async {
    Map<String, dynamic> data = {};
    final file = File(p.join(_dir, 'sync_state.json'));
    if (await file.exists()) {
      data = Map<String, dynamic>.from(jsonDecode(await file.readAsString()));
    }
    data[key] = value;
    await file.writeAsString(jsonEncode(data));
  }
}
