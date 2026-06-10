import 'dart:convert';
import 'dart:html' as html;

/// Web-compatible local storage using browser localStorage.
class LocalStorage {
  static LocalStorage? _instance;

  LocalStorage._();

  static Future<LocalStorage> getInstance() async {
    if (_instance != null) return _instance!;
    _instance = LocalStorage._();
    return _instance!;
  }

  String _key(String name) => 'ordertable:$name';

  // -- Users --
  Future<Map<String, dynamic>?> getUser() async {
    final raw = html.window.localStorage[_key('user')];
    if (raw == null) return null;
    return jsonDecode(raw) as Map<String, dynamic>;
  }

  Future<void> saveUser(Map<String, dynamic> user) async {
    html.window.localStorage[_key('user')] = jsonEncode(user);
  }

  Future<void> removeUser() async {
    html.window.localStorage.remove(_key('user'));
  }

  // -- Tables --
  Future<List<Map<String, dynamic>>> getTables() async {
    final raw = html.window.localStorage[_key('tables')];
    if (raw == null) return [];
    return (jsonDecode(raw) as List<dynamic>).cast<Map<String, dynamic>>();
  }

  Future<void> saveTables(List<Map<String, dynamic>> tables) async {
    html.window.localStorage[_key('tables')] = jsonEncode(tables);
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
    html.window.localStorage.remove(_key('tasks_$id'));
  }

  // -- Tasks --
  Future<List<Map<String, dynamic>>> getTasks(String tableId) async {
    final raw = html.window.localStorage[_key('tasks_$tableId')];
    if (raw == null) return [];
    return (jsonDecode(raw) as List<dynamic>).cast<Map<String, dynamic>>();
  }

  Future<void> saveTasks(String tableId, List<Map<String, dynamic>> tasks) async {
    html.window.localStorage[_key('tasks_$tableId')] = jsonEncode(tasks);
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
    // Find the task by checking all known tables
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
    final raw = html.window.localStorage[_key('pending_ops')];
    if (raw == null) return [];
    return (jsonDecode(raw) as List<dynamic>).cast<Map<String, dynamic>>();
  }

  Future<void> addPendingOp(Map<String, dynamic> op) async {
    final ops = await getPendingOps();
    ops.add(op);
    html.window.localStorage[_key('pending_ops')] = jsonEncode(ops);
  }

  Future<void> removePendingOp(int index) async {
    final ops = await getPendingOps();
    if (index < ops.length) {
      ops.removeAt(index);
      html.window.localStorage[_key('pending_ops')] = jsonEncode(ops);
    }
  }

  Future<void> clearPendingOps() async {
    html.window.localStorage[_key('pending_ops')] = '[]';
  }

  Future<int> getPendingCount() async {
    final ops = await getPendingOps();
    return ops.length;
  }

  // -- Sync State --
  Future<String?> getSyncState(String key) async {
    final raw = html.window.localStorage[_key('sync_state')];
    if (raw == null) return null;
    final data = jsonDecode(raw) as Map<String, dynamic>;
    return data[key]?.toString();
  }

  Future<void> setSyncState(String key, String value) async {
    final raw = html.window.localStorage[_key('sync_state')];
    final data = raw != null ? Map<String, dynamic>.from(jsonDecode(raw)) : <String, dynamic>{};
    data[key] = value;
    html.window.localStorage[_key('sync_state')] = jsonEncode(data);
  }
}
