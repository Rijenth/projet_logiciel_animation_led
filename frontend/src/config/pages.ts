import { LayoutDashboard, Wrench, Eye, PlayCircle } from 'lucide-vue-next'
import { LucideIcon } from 'lucide-vue-next'

export interface PageConfig {
  name: string
  label: string
  path: string
  icon: LucideIcon
  description: string
}

export const pages: PageConfig[] = [
  {
    name: 'Dashboard',
    path: '/',
    label: 'Accueil',
    icon: LayoutDashboard,
    description: "Vue d'ensemble de vos animations",
  },
  {
    name: 'Build',
    path: '/build',
    label: 'Construire',
    icon: Wrench,
    description:
      'Créez une animation image par image à diffuser via le routeur',
  },
  // {
  //   name: 'Preview',
  //   path: '/preview',
  //   label: 'Prévisualiser',
  //   icon: Eye,
  //   description: 'Visualisez le rendu de votre animation avant diffusion',
  // },
  {
    name: 'Start',
    path: '/start',
    label: 'Lancer',
    icon: PlayCircle,
    description: 'Diffusez une animation en temps réel sur le réseau',
  },
]
