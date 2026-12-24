import { useState, type FormEvent } from 'react'
import { Link } from 'react-router'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api } from '../../api/client'
import { unwrap } from '../../api/unwrap'
import { ErrorNote, Field, fieldError, Loading, PageHead } from '../../components/ui'
import { useI18n } from '../../i18n'

export const orgsKey = ['orgs'] as const

export default function OrgsPage() {
  const { t } = useI18n()
  const qc = useQueryClient()
  const orgs = useQuery({ queryKey: orgsKey, queryFn: () => unwrap(api.GET('/v1/orgs')) })
  const [name, setName] = useState('')
  const create = useMutation({
    mutationFn: () => unwrap(api.POST('/v1/orgs', { body: { name } })),
    onSuccess: () => {
      setName('')
      return qc.invalidateQueries({ queryKey: orgsKey })
    },
  })
  const onSubmit = (e: FormEvent) => {
    e.preventDefault()
    create.mutate()
  }

  return (
    <>
      <PageHead title={t('orgs.title')} />
      <form className="inline-form" onSubmit={onSubmit}>
        <Field label={t('orgs.new')} placeholder={t('orgs.name')} value={name} required maxLength={80}
          onChange={(e) => setName(e.target.value)} error={fieldError(create.error, 'name')} />
        <button className="btn btn-primary" type="submit" disabled={create.isPending || !name.trim()}>
          {t('orgs.create')}
        </button>
      </form>
      {create.error && !fieldError(create.error, 'name') && <ErrorNote error={create.error} />}
      {orgs.isPending ? (
        <Loading />
      ) : orgs.error ? (
        <ErrorNote error={orgs.error} onRetry={() => orgs.refetch()} />
      ) : orgs.data.length === 0 ? (
        <p className="empty">{t('orgs.empty')}</p>
      ) : (
        <ul className="cards">
          {orgs.data.map((o) => (
            <li key={o.id} className="card">
              <Link to={`/orgs/${o.id}`}>
                <h2>{o.name}</h2>
              </Link>
              <span className={`tag tag-${o.role}`}>{t(`role.${o.role}`)}</span>
            </li>
          ))}
        </ul>
      )}
    </>
  )
}
