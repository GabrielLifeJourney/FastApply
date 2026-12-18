import { create } from 'zustand'

/**
 * O <dialog> aberto agora, ou null. O modal nativo deixa inerte tudo o que está fora dele, até um popover
 * desenhado por cima: o que precisa receber clique com um modal aberto tem que ser desenhado dentro dele.
 */
export const useDialogoAberto = create<{ dialogo: HTMLDialogElement | null }>(() => ({ dialogo: null }))
