import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/intl.dart';
import '../provider/table_provider.dart';
import '../provider/sync_provider.dart';
import '../widget/table_card.dart';

class HomeScreen extends ConsumerStatefulWidget {
  const HomeScreen({super.key});

  @override
  ConsumerState<HomeScreen> createState() => _HomeScreenState();
}

class _HomeScreenState extends ConsumerState<HomeScreen> {
  String? _selectedDate;

  Future<void> _pickDate() async {
    final initialDate = _selectedDate != null
        ? DateTime.tryParse(_selectedDate!) ?? DateTime.now()
        : DateTime.now();

    final date = await showDatePicker(
      context: context,
      initialDate: initialDate,
      firstDate: DateTime(2020),
      lastDate: DateTime(2030),
    );
    if (date != null && mounted) {
      setState(() => _selectedDate = DateFormat('yyyy-MM-dd').format(date));
    }
  }

  @override
  Widget build(BuildContext context) {
    final tablesAsync = ref.watch(tableListProvider(_selectedDate));
    final syncStatus = ref.watch(syncStatusProvider(null));

    return Scaffold(
      appBar: AppBar(
        title: const Text('Daily OrderTable'),
        actions: [
          syncStatus.when(
            data: (status) => IconButton(
              icon: Icon(
                status.isUpToDate ? Icons.cloud_done : Icons.cloud_sync,
                color: status.isUpToDate ? Colors.green : Colors.orange,
              ),
              tooltip: status.pendingCount > 0 ? '${status.pendingCount} pending' : 'Synced',
              onPressed: () => context.push('/settings'),
            ),
            loading: () => const Padding(
              padding: EdgeInsets.all(12),
              child: SizedBox(width: 24, height: 24, child: CircularProgressIndicator(strokeWidth: 2)),
            ),
            error: (_, __) => const Icon(Icons.cloud_off),
          ),
          IconButton(icon: const Icon(Icons.settings), onPressed: () => context.push('/settings')),
        ],
      ),
      body: Column(
        children: [
          Padding(
            padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 8),
            child: Row(
              children: [
                IconButton(icon: const Icon(Icons.chevron_left), onPressed: () {
                  final current = _selectedDate != null ? DateTime.tryParse(_selectedDate!) ?? DateTime.now() : DateTime.now();
                  setState(() => _selectedDate = DateFormat('yyyy-MM-dd').format(current.subtract(const Duration(days: 1))));
                }),
                Expanded(
                  child: GestureDetector(
                    onTap: _pickDate,
                    child: Text(
                      _selectedDate ?? 'All Dates',
                      textAlign: TextAlign.center,
                      style: Theme.of(context).textTheme.titleMedium,
                    ),
                  ),
                ),
                IconButton(icon: const Icon(Icons.chevron_right), onPressed: () {
                  final current = _selectedDate != null ? DateTime.tryParse(_selectedDate!) ?? DateTime.now() : DateTime.now();
                  setState(() => _selectedDate = DateFormat('yyyy-MM-dd').format(current.add(const Duration(days: 1))));
                }),
                if (_selectedDate != null)
                  IconButton(icon: const Icon(Icons.clear), onPressed: () => setState(() => _selectedDate = null)),
              ],
            ),
          ),
          Expanded(
            child: tablesAsync.when(
              data: (tables) {
                if (tables.isEmpty) {
                  return Center(
                    child: Column(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        Icon(Icons.event_note, size: 64, color: Colors.grey[400]),
                        const SizedBox(height: 16),
                        Text('No tables yet', style: Theme.of(context).textTheme.bodyLarge?.copyWith(color: Colors.grey)),
                        const SizedBox(height: 8),
                        const Text('Tap + to create your first daily table'),
                      ],
                    ),
                  );
                }
                return RefreshIndicator(
                  onRefresh: () async => ref.invalidate(tableListProvider),
                  child: ListView.builder(
                    padding: const EdgeInsets.only(bottom: 80),
                    itemCount: tables.length,
                    itemBuilder: (context, index) => TableCard(table: tables[index]),
                  ),
                );
              },
              loading: () => const Center(child: CircularProgressIndicator()),
              error: (e, _) => Center(child: Text('Error: $e')),
            ),
          ),
        ],
      ),
      floatingActionButton: FloatingActionButton.extended(
        onPressed: () => _showCreateDialog(context),
        icon: const Icon(Icons.add),
        label: const Text('New Table'),
      ),
    );
  }

  void _showCreateDialog(BuildContext context) {
    final titleCtrl = TextEditingController();
    final now = DateTime.now();
    final dateStr = _selectedDate ?? DateFormat('yyyy-MM-dd').format(now);
    final timeStr = '${now.hour.toString().padLeft(2, '0')}:${now.minute.toString().padLeft(2, '0')}';
    final dateCtrl = TextEditingController(text: '$dateStr $timeStr');

    showDialog(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('New Table'),
        content: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            TextField(
              controller: titleCtrl,
              decoration: const InputDecoration(labelText: 'Title', hintText: 'e.g. Today\'s Tasks'),
              autofocus: true,
            ),
            const SizedBox(height: 12),
            TextField(
              controller: dateCtrl,
              decoration: const InputDecoration(labelText: 'Date & Time (YYYY-MM-DD HH:mm)'),
            ),
          ],
        ),
        actions: [
          TextButton(onPressed: () => Navigator.pop(ctx), child: const Text('Cancel')),
          FilledButton(onPressed: () async {
            final title = titleCtrl.text.trim();
            if (title.isEmpty) return;
            try {
              await ref.read(tableNotifierProvider.notifier).create({
                'title': title,
                'table_date': dateCtrl.text.trim(),
              });
              if (ctx.mounted) Navigator.pop(ctx);
            } catch (e) {
              if (ctx.mounted) {
                ScaffoldMessenger.of(ctx).showSnackBar(SnackBar(content: Text('Error: $e')));
              }
            }
          }, child: const Text('Create')),
        ],
      ),
    );
  }
}
