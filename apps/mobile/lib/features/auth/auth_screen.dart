import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:material_ui/material_ui.dart';

import '../../core/problem.dart';
import '../../demo/demo_api.dart';
import '../../l10n/app_localizations.dart';
import '../../providers.dart';
import '../../theme.dart';

class AuthScreen extends ConsumerStatefulWidget {
  const AuthScreen({super.key, required this.register});

  final bool register;

  @override
  ConsumerState<AuthScreen> createState() => _AuthScreenState();
}

class _AuthScreenState extends ConsumerState<AuthScreen> {
  final _form = GlobalKey<FormState>();
  // En la demo la cuenta ya viene escrita, como en la consola web.
  final _email = TextEditingController(text: demoMode ? DemoApi.email : null);
  final _handle = TextEditingController();
  final _password = TextEditingController(text: demoMode ? DemoApi.password : null);
  bool _busy = false;
  ApiException? _error;

  @override
  void dispose() {
    _email.dispose();
    _handle.dispose();
    _password.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    if (!_form.currentState!.validate()) return;
    setState(() {
      _busy = true;
      _error = null;
    });
    final auth = ref.read(authProvider.notifier);
    try {
      if (widget.register) {
        await auth.register(_email.text.trim(), _handle.text.trim(), _password.text);
      } else {
        await auth.login(_email.text.trim(), _password.text);
      }
    } on ApiException catch (e) {
      setState(() => _error = e);
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final t = L10n.of(context);
    final title = widget.register ? t.register : t.login;
    String? required(String? v) => (v == null || v.trim().isEmpty) ? t.required : null;
    final general = _error != null && _error!.fields.isEmpty
        ? (_error!.isNetwork ? t.networkError : _error!.message)
        : null;

    return Scaffold(
      body: SafeArea(
        child: Center(
          child: SingleChildScrollView(
            padding: const EdgeInsets.all(24),
            child: ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 420),
              child: Form(
                key: _form,
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    Text(
                      'CLUTCH',
                      style: Theme.of(context).textTheme.headlineSmall
                          ?.copyWith(color: Palette.accent, letterSpacing: 6, fontWeight: FontWeight.w700),
                    ),
                    const SizedBox(height: 4),
                    Text(t.appTagline, style: const TextStyle(color: Palette.muted)),
                    if (demoMode) ...[
                      const SizedBox(height: 16),
                      Text(t.demoNotice, style: const TextStyle(color: Palette.muted, fontSize: 13)),
                    ],
                    const SizedBox(height: 32),
                    Text(title, style: Theme.of(context).textTheme.headlineMedium),
                    const SizedBox(height: 24),
                    TextFormField(
                      controller: _email,
                      keyboardType: TextInputType.emailAddress,
                      autofillHints: const [AutofillHints.email],
                      textInputAction: TextInputAction.next,
                      decoration: InputDecoration(labelText: t.email, errorText: _error?.fields['email']),
                      validator: (v) => required(v) ?? (v!.contains('@') ? null : t.invalidEmail),
                    ),
                    if (widget.register) ...[
                      const SizedBox(height: 16),
                      TextFormField(
                        controller: _handle,
                        autofillHints: const [AutofillHints.username],
                        textInputAction: TextInputAction.next,
                        decoration: InputDecoration(
                          labelText: t.handle,
                          helperText: t.handleHint,
                          errorText: _error?.fields['handle'],
                        ),
                        validator: required,
                      ),
                    ],
                    const SizedBox(height: 16),
                    TextFormField(
                      controller: _password,
                      obscureText: true,
                      autofillHints: [widget.register ? AutofillHints.newPassword : AutofillHints.password],
                      onFieldSubmitted: (_) => _submit(),
                      decoration: InputDecoration(
                        labelText: t.password,
                        helperText: widget.register ? t.passwordHint : null,
                        errorText: _error?.fields['password'],
                      ),
                      validator: required,
                    ),
                    if (general != null) ...[
                      const SizedBox(height: 16),
                      Semantics(
                        liveRegion: true,
                        child: Text(general, style: const TextStyle(color: Palette.danger)),
                      ),
                    ],
                    const SizedBox(height: 24),
                    FilledButton(onPressed: _busy ? null : _submit, child: Text(title)),
                    const SizedBox(height: 8),
                    TextButton(
                      onPressed: () => context.go(widget.register ? '/login' : '/register'),
                      child: Text(widget.register ? t.haveAccount : t.noAccount),
                    ),
                  ],
                ),
              ),
            ),
          ),
        ),
      ),
    );
  }
}
