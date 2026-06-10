import 'package:dio/dio.dart';

class TaskApi {
  final Dio _dio;

  TaskApi(this._dio);

  Future<Map<String, dynamic>> listByTable(String tableId) async {
    final res = await _dio.get('/tables/$tableId/tasks');
    return res.data['data'];
  }

  Future<Map<String, dynamic>> create(String tableId, Map<String, dynamic> data) async {
    final res = await _dio.post('/tables/$tableId/tasks', data: data);
    return res.data['data'];
  }

  Future<Map<String, dynamic>> getById(String id) async {
    final res = await _dio.get('/tasks/$id');
    return res.data['data'];
  }

  Future<Map<String, dynamic>> update(String id, Map<String, dynamic> data) async {
    final res = await _dio.put('/tasks/$id', data: data);
    return res.data['data'];
  }

  Future<void> delete(String id) async {
    await _dio.delete('/tasks/$id');
  }

  Future<void> reorder(Map<String, dynamic> data) async {
    await _dio.put('/tasks/reorder', data: data);
  }
}
