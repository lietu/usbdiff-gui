<script lang="ts">
  import {GetInitialData} from '../wailsjs/go/main/App.js'
  import {EventsOff, EventsOn} from "../wailsjs/runtime";
  import {onMount, afterUpdate} from "svelte";
  import {writable} from "svelte/store";

  type Row = {
    change: string
    time: number
    device: string
  }

  let rawData: Row[] = []
  let data = writable<Row[]>(rawData)

  function setData(_data: Row[]) {
    data.set(_data)
    rawData = _data
  }

  function addRow(row: Row) {
    rawData.push(row)
    data.set(rawData)
  }

  function timeFormat(ts) {
    return new Date(ts).toLocaleString()
  }

  afterUpdate(() => {
    // Scroll to bottom
    window.scrollTo(0, document.body.scrollHeight);
  })

  onMount(() => {
    GetInitialData()
    EventsOff("setData")
    EventsOn("setData", setData)
    EventsOff("addRow")
    EventsOn("addRow", addRow)
  })
</script>

<main>
  <table>
    <thead>
    <tr>
      <th></th>
      <th>When</th>
      <th>Device</th>
    </tr>
    </thead>
    <tbody>
    {#each $data as row}
      <tr class={row.change === "" ? "initial" : row.change}>
        <td class="change">
          {#if row.change === "add"}
            +
          {:else if row.change === "remove"}
            -
          {:else}
            &nbsp;
          {/if}
        </td>
        <td class="time">
          {#if row.time !== 0}
            {timeFormat(row.time)}
          {:else}
            Initial
          {/if}
        </td>
        <td class="device">{row.device}</td>
      </tr>
    {/each}
    </tbody>
  </table>
</main>

<style lang="scss">
  @use "@picocss/pico/css/pico.min.css";

  :global(html, body) {
    background-color: rgba(19, 23, 31, 1);
  }

  .change {
    text-align: center;
    white-space: nowrap;
    font-weight: bold;
    font-size: 1.2rem;
  }

  .time {
    white-space: nowrap;
    min-width: 200px;
  }

  .initial td {
    font-style: italic;
    color: gray
  }

  .add td {
    color: #c0ffc0;
  }

  .add td.change {
    color: #7CFC00;
  }

  .remove td {
    color: #ffc0c0;
  }

  .remove td.change {
    color: #ff1264;
  }
</style>
