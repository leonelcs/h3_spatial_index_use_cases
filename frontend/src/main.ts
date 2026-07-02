import 'maplibre-gl/dist/maplibre-gl.css'
import type { H3Index } from './types'
import { initMap } from './map'
import { renderCells } from './h3layer'

const RESOLUTIONS = [3, 5, 7, 10] as const
type Resolution = (typeof RESOLUTIONS)[number]

const MAX_SHOWN = 15

async function loadIndex(): Promise<H3Index> {
  const response = await fetch('/h3index.json')
  if (!response.ok) {
    throw new Error(
      `Failed to load h3index.json (HTTP ${response.status}).\n` +
      `Run "go run ./cmd/h3demo" in the project root first to generate the data file.`,
    )
  }
  return response.json() as Promise<H3Index>
}

function updateResolutionInfo(resolution: Resolution, descriptions: Record<string, string>): void {
  const resNumber = document.getElementById('res-number')
  const resDesc = document.getElementById('res-desc')
  if (resNumber) resNumber.textContent = String(resolution)
  if (resDesc) resDesc.textContent = descriptions[String(resolution)] ?? ''
}

function updateCellInfo(cellId: string, count: number, driverNames: string[]): void {
  const cellInfo = document.getElementById('cell-info')
  if (!cellInfo) return

  const shown = driverNames.slice(0, MAX_SHOWN)
  const overflow = driverNames.length - shown.length

  const overflowItem = overflow > 0
    ? `<li class="overflow">+ ${overflow} more</li>`
    : ''

  cellInfo.innerHTML = `
    <div id="cell-id">${cellId}</div>
    <div id="cell-count">${count} driver${count !== 1 ? 's' : ''}</div>
    <ul id="cell-locations">
      ${shown.map((n) => `<li>${n}</li>`).join('')}
      ${overflowItem}
    </ul>
  `
}

function setActiveButton(resolution: Resolution): void {
  document.querySelectorAll<HTMLButtonElement>('.res-btn').forEach((btn) => {
    btn.classList.toggle('active', btn.dataset.res === String(resolution))
  })
}

async function main(): Promise<void> {
  const index = await loadIndex()
  const map = initMap('map')
  let currentResolution: Resolution = 10

  map.on('load', () => {
    updateResolutionInfo(currentResolution, index.resolution_descriptions)
    renderCells(map, index.drivers, currentResolution, updateCellInfo)

    document.querySelectorAll<HTMLButtonElement>('.res-btn').forEach((btn) => {
      btn.addEventListener('click', () => {
        const res = Number(btn.dataset.res) as Resolution
        if (!RESOLUTIONS.includes(res)) return
        currentResolution = res
        setActiveButton(res)
        updateResolutionInfo(res, index.resolution_descriptions)
        renderCells(map, index.drivers, res, updateCellInfo)
      })
    })
  })
}

main().catch((err: Error) => {
  console.error(err)
  document.body.innerHTML = `<pre style="color:#e74c3c;padding:20px;font-family:monospace">${err.message}</pre>`
})
