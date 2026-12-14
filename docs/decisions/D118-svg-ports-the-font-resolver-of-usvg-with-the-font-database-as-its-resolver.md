# D118. `svg` ports the font resolver of usvg with the font database as its resolver

Status: Proposed, amends D36, D37 and D57.

The commit `f0a35db1` of resvg replaces the font database of the options of
usvg with the trait `FontResolver`. A resolver selects a face for a font,
selects a face for the fallback of a character, and loads the data of a
face. The parser takes the resolver in a new struct `Resolvers`, with the
resolver of the images. A `Tree` gives the data of the faces that its glyphs
use with `Tree::font`, and a glyph names its face with a `FontKey`. The
crate fontdb is optional, and its database becomes a resolver through the
type `FontdbResolver`. The commit `65db651c` removes the bounds `Send` and
`Sync` from the trait.

On 2026-12-14 the maintainers chose to port this API, and to remove the old
API unless the port leaves something that it does not cover. The
`FontDatabase` of `svg` is the port of fontdb, so it becomes the port of
`FontdbResolver`. This decision records how the port maps the API to Go,
and what it keeps.

## The decision

1. `FontResolver` is a Go interface with the methods `SelectFont`,
   `SelectFallback` and `Load`. `FontKey` is a `uint64`, and `FontData`
   holds the bytes of the font file and the index of the face.
   `Tree.Font(key)` returns the data of a face that a glyph of the tree
   uses, and `PositionedGlyph.Font` is a `FontKey`.
2. The struct `Resolvers` has no port. Its fields are the options
   `WithImageHrefResolver` and `WithFontResolver` of the parser, as D20 asks
   for each field that a user sets. Without `WithFontResolver`, the parser
   has no fonts, as `Resolvers::default` of usvg.
3. `*FontDatabase` implements `FontResolver`. Its methods are the methods of
   `FontdbResolver`. There is no type `FontdbResolver`. `FontdbResolver`
   gives each face the key of its index in the database. The database never
   removes a face, so that index is the ID of the face, and `FontKey` takes
   the place of `FontID` in the whole API of the database, such as
   `FaceInfo.ID`, `Query`, `FaceFont` and `ColorGlyph`.
4. `FontdbResolver::new` makes its database the first time that text needs
   a font. The database has no such step. It reads the data of a font file
   only when a face of it is used, and the `Renderer` loads the fonts of the
   system on its first call (D36). `FontdbResolver::system` is
   `LoadOSFonts` (D46).
5. The `FontData` of a `FontDatabase` holds the font file that the database
   keeps, in a private field. The layout of text then reads the face that
   the database parsed once, as item 1 of D57 says. The `FontData` of
   another resolver is parsed once for each tree, as usvg parses it.
6. The fallback of the database logs its warning, "Fallback from A to B.",
   to the logger of `WithFontDatabaseLogger`. The warning "No match for a
   font-family" moved to the layout in usvg, and it goes to the logger of
   `WithLogger`.
7. These parts of the old API are removed: `Tree.FontDB`, `FontID`,
   `FontSelectionFn`, `FallbackSelectionFn`, the struct `FontResolver`,
   `DefaultFontSelector`, `DefaultFallbackSelector`, `WithFontDatabase` and
   `FontDatabase.FaceData`. `FontDatabase.Load` gives the data of a face,
   and `FontDatabase.SelectFallback` is the fallback of the database.
8. The options `WithFontFile`, `WithFontFS`, `WithSerifFamily`,
   `WithSansSerifFamily`, `WithCursiveFamily`, `WithFantasyFamily` and
   `WithMonospaceFamily` stay, as options of the `Renderer` only. They add
   fonts to the database that the renderer makes and set its generic
   families, in the order of the options and before the fonts of the
   system. The parser and `ShapeText` ignore them. With
   `WithFontResolver`, the renderer makes no database, loads no font and
   sets no family, as it did with `WithFontDatabase`.
9. `lottie.WithFontDatabase` stays. `lottie` queries the database itself
   (D79), and that option is not a part of the API of usvg.

## Why

A Go interface is the port of a Rust trait. The struct `Resolvers` holds the
values that the caller sets for one parse, and the options of the parser
already hold such values (D20). An option for each field keeps the
signatures of `FromData` and the other functions of the parser.

`FontdbResolver` holds a fontdb database and maps its IDs to keys. The
`FontDatabase` of `svg` already numbers its faces as `FontdbResolver` does,
so a second type adds a map that does nothing. A program that keeps a
`FontDatabase`, such as ivy, uses the keys of the glyphs of a tree with the
methods of the database, as it used the IDs before.

usvg parses a face with skrifa, which reads the tables only when they are
used. go-text parses each table of a face when it makes the font, so a parse
for each tree costs much more than in usvg. Item 1 of D57 already gives the
parsed face to a program, and item 5 keeps that one parse for the layout.

The renderer of D36 loads the fonts of the system, adds the fonts of the
program, and chooses the generic families from lists of candidates. The
port has no API that does this, so the options of item 8 stay for the
renderer. The parser lost its font database in usvg, so these options no
longer apply to it.

## What changes

1. D36, item 4: `WithFontDatabase` becomes `WithFontResolver`. The options
   of item 8 join the options of the renderer of item 2 of D36.
2. D37, item 1: `ShapeText` takes its fonts from `WithFontResolver`.
3. D57: the methods of the database take a `FontKey`, and item 3 names
   `FontDatabase.SelectFallback` in place of `DefaultFallbackSelector`.
4. `pdfsvg` takes the fonts of a tree with `Tree.Font`, as krilla-svg does
   since the commits `eaf38bbe` and `f419d187` of krilla.

## When upstream changes

If usvg adds an API that makes or configures a font database for a
renderer, port it and remove the options of item 8. If go-text parses the
tables of a face on demand, remove the private field of item 5 and parse
the face for each tree, as usvg does.
