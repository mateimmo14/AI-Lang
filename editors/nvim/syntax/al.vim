if exists("b:current_syntax")
  finish
endif

" Comments
syntax match alComment "#.*$" contains=@Spell

" Keywords & directives
syntax keyword alControl if else for step function template
syntax keyword alDirective name type file run new edit import context embed as rule avoid note verify code param
syntax keyword alBuiltin prompt add

" Methods on prompt values
syntax match alMethod "\.\s*\zs\(proceed\|with\|expect\)\ze\s*("

" Function and template names
syntax match alFunctionName "\<\(function\)\s\+\zs[A-Za-z_][A-Za-z0-9_]*\(\.[A-Za-z_][A-Za-z0-9_]*\)*\ze\s*:"
syntax match alTemplateName "\<\(template\)\s\+\zs[A-Za-z_][A-Za-z0-9_]*\ze\s*("

" String interpolation (${var}) and escaped \${
syntax match alEscapedInterp "\\\${" contained
syntax region alInterpolation matchgroup=alInterpDelim start="\${" end="}" contained
syntax match alInterpVar "[A-Za-z_][A-Za-z0-9_]*" contained containedin=alInterpolation

" String literals
syntax match alEscape "\\." contained
syntax region alTripleString start='"""' end='"""' contains=alEscapedInterp,alInterpolation,alEscape,@Spell
syntax region alTripleString start="'''" end="'''" contains=alEscapedInterp,alInterpolation,alEscape,@Spell
syntax region alString start=+"+ skip=+\\\\\|\\"+ end=+"+ oneline contains=alEscapedInterp,alInterpolation,alEscape,@Spell
syntax region alString start=+'+ skip=+\\\\\|\\'+ end=+'+ oneline contains=alEscapedInterp,alInterpolation,alEscape,@Spell

" Embedded syntax highlighting for `code "<lang>":` blocks
function! s:AlangEmbedSyntax(lang, group, syntax_file) abort
  unlet! b:current_syntax
  execute 'silent! syntax include @' . a:group . ' syntax/' . a:syntax_file . '.vim'
  if exists('b:current_syntax')
    execute 'syntax region alCodeBlock_' . a:group
          \ . ' matchgroup=alDirective'
          \ . ' start="^\z(\s*\)code\s\+[\"'']' . a:lang . '[\"'']\s*:\s*\(#.*\)\?$"'
          \ . ' end="^\z1\s\@!\|^\S"'
          \ . ' keepend contains=@' . a:group
  endif
endfunction

call s:AlangEmbedSyntax('go', 'alGo', 'go')
call s:AlangEmbedSyntax('python\|py', 'alPython', 'python')
call s:AlangEmbedSyntax('javascript\|js', 'alJS', 'javascript')
call s:AlangEmbedSyntax('typescript\|ts', 'alTS', 'typescript')
call s:AlangEmbedSyntax('sh\|bash', 'alSh', 'sh')
call s:AlangEmbedSyntax('json', 'alJSON', 'json')
call s:AlangEmbedSyntax('yaml\|yml', 'alYAML', 'yaml')
call s:AlangEmbedSyntax('sql', 'alSQL', 'sql')
call s:AlangEmbedSyntax('rust\|rs', 'alRust', 'rust')

" Operators
syntax match alOperator "[=+.:(),]"

" Highlight links
highlight default link alComment Comment
highlight default link alControl Keyword
highlight default link alDirective Statement
highlight default link alBuiltin Function
highlight default link alMethod Function
highlight default link alFunctionName Title
highlight default link alTemplateName Title
highlight default link alString String
highlight default link alTripleString String
highlight default link alEscape SpecialChar
highlight default link alEscapedInterp SpecialChar
highlight default link alInterpDelim Special
highlight default link alInterpVar Identifier
highlight default link alOperator Operator

let b:current_syntax = "al"
