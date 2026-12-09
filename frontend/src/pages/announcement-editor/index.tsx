import { ExistingAnnouncement } from './ui/editor'
import { NewAnnouncement } from './ui/new-announcement'
import './editor.css'

export function AnnouncementEditor({ id }: { id?: string }) {
  return id ? <ExistingAnnouncement key={id} id={id} /> : <NewAnnouncement />
}
