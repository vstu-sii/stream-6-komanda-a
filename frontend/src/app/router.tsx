import { AnnouncementEditor } from '@/pages/announcement-editor'
import { EventPublic } from '@/pages/event-public'

export function Router() {
  const path = window.location.pathname
  const route = /^\/(editor|events)\/([a-zA-Z0-9_-]+)\/?$/.exec(path)
  const isPublic = route?.[1] === 'events'
  let page
  if (path === '/' || route?.[1] === 'editor') {
    page = <AnnouncementEditor id={route?.[2]} />
  } else if (isPublic) {
    page = <EventPublic key={route[2]} id={route[2]} />
  } else {
    page = <main className="notice-page"><h1>Страница не найдена</h1><a href="/">Открыть редактор</a></main>
  }
  return <div className={path === '/' ? 'studio-create' : undefined}>
    <header className="masthead">
      <div className="masthead-inner">
        <a className="wordmark" href="/" aria-label="Тираж — главная"><span className="print-mark" aria-hidden="true"><i /><i /><i /></span>Тираж</a>
        {path !== '/' && <span className="masthead-section">{isPublic ? 'Страница мероприятия' : 'Студия анонсов'}</span>}
      </div>
    </header>
    {page}
  </div>
}
