import 'maplibre-gl/dist/maplibre-gl.css'
import type { H3Index } from './types'
import { initMap } from './map'
import { renderCells } from './h3layer'

const RESOLUTIONS = [3, 5, 7, 10] as const
type Resolution = (typeof RESOLUTIONS)[number]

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

function updateCellInfo(cellId: string, locationNames: string[]): void {
  const cellInfo = document.getElementById('cell-info')
  if (!cellInfo) return
  cellInfo.innerHTML = `
    <div id="cell-id">${cellId}</div>
    <ul id="cell-locations">
      ${locationNames.map((n) => `<li>${n}</li>`).join('')}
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
    renderCells(map, index.locations, currentResolution, updateCellInfo)

    document.querySelectorAll<HTMLButtonElement>('.res-btn').forEach((btn) => {
      btn.addEventListener('click', () => {
        const res = Number(btn.dataset.res) as Resolution
        if (!RESOLUTIONS.includes(res)) return
        currentResolution = res
        setActiveButton(res)
        updateResolutionInfo(res, index.resolution_descriptions)
        renderCells(map, index.locations, res, updateCellInfo)
      })
    })
  })
}

main().catch((err: Error) => {
  console.error(err)
  document.body.innerHTML = `<pre style="color:#e74c3c;padding:20px;font-family:monospace">${err.message}</pre>`
})
