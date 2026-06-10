import 'package:dio/dio.dart';

class SyncApi {
  final Dio _dio;

  SyncApi(this._dio);

  Future<Map<String, dynamic>> push(List<Map<String, dynamic>> operations) async {
    final res = await _dio.post('/sync/push', data: {
      'operations': operations,
    });
    return res.data['data'];
  }

  Future<Map<String, dynamic>> pull({int cursor = 0, int limit = 500}) async {
    final res = await _dio.get('/sync/pull', queryParameters: {
      'cursor': cursor,
      'limit': limit,
    });
    return res.data['data'];
  }

  Future<Map<String, dynamic>> status() async {
    final res = await _dio.get('/sync/status');
    return res.data['data'];
  }
}
