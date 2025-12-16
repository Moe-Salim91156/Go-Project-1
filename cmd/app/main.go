/* ************************************************************************** */
/*                                                                            */
/*                                                        :::      ::::::::   */
/*   main.go                                            :+:      :+:    :+:   */
/*                                                    +:+ +:+         +:+     */
/*   By: moe <marvin@42.fr>                         +#+  +:+       +#+        */
/*                                                +#+#+#+#+#+   +#+           */
/*   Created: 2025/12/16 22:43:49 by moe               #+#    #+#             */
/*   Updated: 2025/12/16 22:43:51 by moe              ###   ########.fr       */
/*                                                                            */
/* ************************************************************************** */

package main

import (
	"log"
	"os"

	"go-project-1/internal/analyzer"
	"go-project-1/internal/filehandler"
	"go-project-1/internal/reporter"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("Usage: app <filename>")
	}

	lines, err := filehandler.ReadLines(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}

	stats := analyzer.AnalyzeLines(lines)
	reporter.PrintStats(stats)
}
