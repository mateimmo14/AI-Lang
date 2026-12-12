if exists("b:did_indent")
  finish
endif
let b:did_indent = 1

setlocal indentexpr=GetAlangIndent(v:lnum)
setlocal indentkeys=o,O,0=else:,:

function! GetAlangIndent(lnum) abort
  let l:prev = prevnonblank(a:lnum - 1)
  if l:prev == 0
    return 0
  endif

  let l:prev_line = getline(l:prev)
  let l:indent = indent(l:prev)
  let l:cur_line = getline(a:lnum)

  if l:cur_line =~# '^\s*else\s*:'
    return max([0, l:indent - shiftwidth()])
  endif

  if l:prev_line =~# ':\s*\(#.*\)\?$'
    return l:indent + shiftwidth()
  endif

  return l:indent
endfunction
