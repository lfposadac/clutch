// Textos de la interfaz. en.ts debe tener exactamente las mismas claves: el
// tipo Messages lo exige al compilar.
export const es = {
  'app.tagline': 'Torneos de esports sin hojas de cálculo',
  'nav.skip': 'Saltar al contenido',
  'nav.main': 'Principal',
  'nav.orgs': 'Organizaciones',
  'nav.logout': 'Salir',
  'nav.lang': 'English',
  'auth.login': 'Entrar',
  'auth.register': 'Crear cuenta',
  'auth.email': 'Correo',
  'auth.password': 'Contraseña',
  'auth.handle': 'Alias',
  'auth.handleHint': 'Público, 3 a 24 letras, números, punto, guion o guion bajo',
  'auth.passwordHint': 'Mínimo 10 caracteres',
  'auth.noAccount': '¿No tienes cuenta?',
  'auth.haveAccount': '¿Ya tienes cuenta?',
  'orgs.title': 'Tus organizaciones',
  'orgs.empty': 'Todavía no perteneces a ninguna organización. Crea la primera para publicar torneos.',
  'orgs.new': 'Nueva organización',
  'orgs.name': 'Nombre',
  'orgs.create': 'Crear',
  'role.owner': 'Dueño',
  'role.admin': 'Admin',
  'role.staff': 'Staff',
  'common.loading': 'Cargando…',
  'common.error': 'Algo salió mal',
  'common.retry': 'Reintentar',
  'common.cancel': 'Cancelar',
  'common.notFound': 'No encontramos esa página.',
} as const

export type MessageKey = keyof typeof es
export type Messages = Record<MessageKey, string>
