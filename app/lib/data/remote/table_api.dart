import 'package:dio/dio.dart';

class TableApi {
  final Dio _dio;

  TableApi(this._dio);

  Future<Map<String, dynamic>> list({String? date, bool? archived}) async {
    final params = <String, dynamic>{};
    if (date != null) params['date'] = date;
    if (archived != null) params['archived'] = archived.toString();
    final res = await _dio.get('/tables', queryParameters: params.isNotEmpty ? params : null);
    return res.data['data'];
  }

  Future<Map<String, dynamic>> create(Map<String, dynamic> data) async {
    final res = await _dio.post('/tables', data: data);
    return res.data['data'];
  }

  Future<Map<String, dynamic>> getById(String id) async {
    final res = await _dio.get('/tables/$id');
    return res.data['data'];
  }

  Future<Map<String, dynamic>> update(String id, Map<String, dynamic> data) async {
    final res = await _dio.put('/tables/$id', data: data);
    return res.data['data'];
  }

  Future<void> delete(String id) async {
    await _dio.delete('/tables/$id');
  }

  Future<void> share(String tableId, String username, String permission) async {
    await _dio.post('/tables/$tableId/share', data: {
      'username': username,
      'permission': permission,
    });
  }

  Future<void> unshare(String tableId, String userId) async {
    await _dio.delete('/tables/$tableId/share/$userId');
  }
}
