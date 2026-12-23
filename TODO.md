{
    "title": "OSF, A Go package support Open Screenplay Format"
}

# Action Items

## Next

- [ ] implement a txt2osf demonstration
- [ ] validate ToXML() after FromFountain() can be read by FadeIn

## Someday, Maybe

- [ ] write and osf2html using [scrippets](https://fountain.io/scrippets) approach
- [ ] add support for Ron Severdia's Open Screenplay Format 2.1 spec
    - rename divergent structs' xml defs with 20 and 21 suffix
    - make sure they are all 20/21 structs are treated as tag ",omitempty" 
    - duplicate String methods as needed
    - Parse, ParseFile should work without sniffing using a single struct tree for 1.2, 2.0 or 2.1 

## Reference links

- [Fountain](https://fountain.io)
- [Open Screenplay Format 2.0](https://sourceforge.net/projects/openscrfmt/) (the one targeted by osf.go)
- [Open Screenplay Format 2.1](https://github.com/severdia/Open-Screenplay-Format)
- [Fade In](https://www.fadeinpro.com)
- [Open Screenplay Format by Kent Tessman](http://www.kenttessman.com/2012/02/open-screenplay-format/)
- [screenplay-parser](https://github.com/azcoppen/screenplay-parser) - a PHP repo with a really nice README.md discussing format and conversion issues and challenges


## Verification

- [ ] Open a generated .osf in Fade In by hand and record the result (needs a machine with Fade In).
