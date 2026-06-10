import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import '../provider/auth_provider.dart';
import '../provider/sync_provider.dart';
import '../core/config.dart';

class SettingsScreen extends ConsumerStatefulWidget {
  const SettingsScreen({super.key});

  @override
  ConsumerState<SettingsScreen> createState() => _SettingsScreenState();
}

class _SettingsScreenState extends ConsumerState<SettingsScreen> {
  final _serverUrlCtrl = TextEditingController();

  @override
  void initState() {
    super.initState();
    _serverUrlCtrl.text = AppConfig.baseUrl;
  }

  @override
  void dispose() {
    _serverUrlCtrl.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final syncStatus = ref.watch(syncStatusProvider(null));

    return Scaffold(
      appBar: AppBar(title: const Text('Settings')),
      body: ListView(
        children: [
          // Sync status section
          const _SectionHeader(title: 'Sync Status'),
          syncStatus.when(
            data: (status) => ListTile(
              leading: Icon(
                status.isUpToDate ? Icons.cloud_done : Icons.cloud_sync,
                color: status.isUpToDate ? Colors.green : Colors.orange,
              ),
              title: Text(status.isUpToDate ? 'Up to date' : '${status.pendingCount} pending'),
              subtitle: Text(status.lastSyncText),
            ),
            loading: () => const ListTile(
              leading: SizedBox(width: 24, height: 24, child: CircularProgressIndicator(strokeWidth: 2)),
              title: Text('Checking...'),
            ),
            error: (_, __) => const ListTile(
              leading: Icon(Icons.cloud_off, color: Colors.red),
              title: Text('Sync error'),
            ),
          ),
          const Divider(),

          // Server config section
          const _SectionHeader(title: 'Server Configuration'),
          Padding(
            padding: const EdgeInsets.symmetric(horizontal: 16),
            child: TextField(
              controller: _serverUrlCtrl,
              decoration: const InputDecoration(
                labelText: 'Server URL',
                hintText: 'http://your-nas:8080',
                border: OutlineInputBorder(),
              ),
              onChanged: (value) {
                AppConfig.setCustomBaseUrl(value);
              },
            ),
          ),
          const SizedBox(height: 16),
          const Divider(),

          // Account section
          const _SectionHeader(title: 'Account'),
          ListTile(
            leading: const Icon(Icons.logout),
            title: const Text('Log Out'),
            onTap: () async {
              final confirmed = await showDialog<bool>(
                context: context,
                builder: (ctx) => AlertDialog(
                  title: const Text('Log Out'),
                  content: const Text('Are you sure you want to log out?'),
                  actions: [
                    TextButton(onPressed: () => Navigator.pop(ctx, false), child: const Text('Cancel')),
                    TextButton(onPressed: () => Navigator.pop(ctx, true), child: const Text('Log Out')),
                  ],
                ),
              );
              if (confirmed == true && context.mounted) {
                await ref.read(authStateProvider.notifier).logout();
                if (context.mounted) context.go('/login');
              }
            },
          ),
          const Divider(),

          // About section
          const _SectionHeader(title: 'About'),
          const ListTile(
            leading: Icon(Icons.info),
            title: Text('Daily OrderTable'),
            subtitle: Text('Version 1.0.0'),
          ),
        ],
      ),
    );
  }
}

class _SectionHeader extends StatelessWidget {
  final String title;
  const _SectionHeader({required this.title});

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.fromLTRB(16, 16, 16, 4),
      child: Text(
        title,
        style: Theme.of(context).textTheme.titleSmall?.copyWith(
              color: Theme.of(context).colorScheme.primary,
              fontWeight: FontWeight.bold,
            ),
      ),
    );
  }
}
